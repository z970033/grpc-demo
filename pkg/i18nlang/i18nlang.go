package i18nlang

import (
	"context"
	"fmt"
	"grpc-demo/base/cache"
	"grpc-demo/pkg/user"
	"strings"
	"sync/atomic"
	"time"
)

// ---------- 初始化----------

type (
	// Service 是你 I18nService 需要符合的最小介面。
	// 你的 application.IService 只要有這個方法即可被注入。
	Service interface {
		GetI18NLanguage(ctx context.Context, logicMsg, lang string) string
		GetTranslationsByKeys(ctx context.Context, keys []string, lang string) map[string]string
	}

	// Tool 是 i18nlang 的主要物件
	Tool struct {
		svc     Service
		timeout time.Duration
		cache   *cache.Manager
	}
)

const (
	cacheKey = "language"
	cacheTTL = 30 * time.Minute
)

// New 初始化，預先注入 i18nService
func New(svc Service, opts ...Option) *Tool {
	t := &Tool{svc: svc, timeout: 3 * time.Second} // 預設 3s 超時
	for _, o := range opts {
		o(t)
	}

	return t
}

// ---------- 全域預設語系 ----------

// 用 atomic.Value 來存取目前全域語系
var defaultLang atomic.Value // string

// 預設en
func init() { defaultLang.Store("en") }

// WithLang 將語系放入 defaultLang
func WithLang(lang string) {
	if lang == "" {
		lang = "en"
	}

	defaultLang.Store(lang)
}

// GetLang 取目前語系
func GetLang() string {
	if v, ok := defaultLang.Load().(string); ok {
		return v
	}

	return ""
}

// ---------- 工具 ----------

// Option 定義可選參數
type Option func(*Tool)

// WithTimeout 設定 DB 存取的 timeout 時間
func WithTimeout(d time.Duration) Option { return func(t *Tool) { t.timeout = d } }

// WithCache 用來注入 Cache
func WithCache(c *cache.Manager) Option {
	return func(t *Tool) {
		t.cache = c
	}
}

// StrReplace 取字典檔，並做字串替換
func (t *Tool) StrReplace(ctx context.Context, langKey string, parts ...[]string) string {
	// 取DB字典檔
	subject := t.svc.GetI18NLanguage(ctx, langKey, t.getLang(ctx))

	// 字典檔不存在 or 替換標籤與替換字元數量不對
	if subject == "" || len(parts) != 2 {
		return subject
	}

	// 取替換標籤與替換字元
	tokens := parts[0]

	replacements := parts[1]
	if len(tokens) == 0 || len(replacements) == 0 || len(tokens) != len(replacements) {
		// 替換設定錯誤
		return subject
	}

	return strReplaceSequentialToken(subject, tokens, replacements)
}

// 替換字元
//
//	tokens = 替換標籤 (ex: []string{"%s", "%e", "%d"})
//	replacements = 替換字元 (ex: []string{"tag1", "tag2", "tag3"})
func strReplaceSequentialToken(subject string, tokens, replacements []string) string {
	if len(tokens) == 0 || len(replacements) == 0 || len(tokens) != len(replacements) {
		return subject
	}

	// 先建立最終的替換結果，使用 strings.Builder 來累積
	var final strings.Builder

	// 預估結果長度，減少記憶體重新配置次數
	final.Grow(len(subject))

	// copy原本的字串，來替換
	rest := subject

	// 迴圈尋找並替換
	for i := 0; i < len(tokens); i++ {
		// 目前的 token(替代字元)
		tok := tokens[i]
		if tok == "" {
			continue // 跳過空 token，避免 Index=0 的無限迴圈
		}

		// 剩下字串中找 目前的 token
		pos := strings.Index(rest, tok)

		// 剩下的字串沒有token替代字元了
		if pos < 0 {
			// 後面期待的 token 找不到了，直接把剩下的字串寫回
			final.WriteString(rest)
			return final.String()
		}

		// 先寫 token 前面的部分
		final.WriteString(rest[:pos])

		// 寫入替換字串（若替換值不足，就保留原 token）
		if i < len(replacements) {
			// 有對應的替換字串
			final.WriteString(replacements[i])
		} else {
			// 沒有對應的替換字串，保留原佔位符
			final.WriteString(tok)
		}

		// 往 token 之後繼續掃
		rest = rest[pos+len(tok):]
	}

	// 寫回最後一段殘餘
	final.WriteString(rest)

	// 回傳結果
	return final.String()
}

// Translate 取得指定語系的翻譯文字，並將 args 套入 fmt 佔位符。
// 若 context 中無使用者，預設語系為 "zh-cn"。
// args 順序需與翻譯文字中的佔位符對應，否則會出現格式化錯誤。
func (t *Tool) Translate(ctx context.Context, langKey string, args ...any) string {
	lang := t.getLang(ctx)

	getSubject := func() string {
		subject := t.svc.GetI18NLanguage(ctx, langKey, lang)
		if subject == "" {
			return langKey
		}

		return subject
	}

	var subject string

	if t.cache != nil {
		cacheOption := cache.Option{Key: t.cache.Key(cacheKey, lang), TTL: cacheTTL}

		val, err := t.cache.Memory.Take(ctx, cacheOption, func() (any, error) {
			// cache 完全沒有這個 key，初始化一個 map 存入
			return map[string]string{langKey: getSubject()}, nil
		})
		if err == nil {
			if cachedMap, ok := val.(map[string]string); ok {
				if v, exists := cachedMap[langKey]; exists {
					subject = v
				} else {
					// map 存在但沒有這個 langKey，補進去
					subject = getSubject()
					cachedMap[langKey] = subject
					t.cache.Memory.Set(cacheOption, cachedMap)
				}
			} else {
				subject = getSubject()
			}
		} else {
			subject = getSubject()
		}
	} else {
		subject = getSubject()
	}

	if len(args) == 0 {
		return subject
	}

	return fmt.Sprintf(subject, args...)
}

// GetTranslationsByKeys 批次取得翻譯
func (t *Tool) GetTranslationsByKeys(ctx context.Context, keys []string) map[string]string {
	if len(keys) == 0 {
		return map[string]string{}
	}

	lang := t.getLang(ctx)

	// 沒設定快取，直接查db
	if t.cache == nil {
		return t.svc.GetTranslationsByKeys(ctx, keys, lang)
	}

	cacheOption := cache.Option{Key: t.cache.Key(cacheKey, lang), TTL: cacheTTL}

	val, err := t.cache.Memory.Take(ctx, cacheOption, func() (any, error) {
		return t.svc.GetTranslationsByKeys(ctx, keys, lang), nil
	})
	if err != nil {
		return t.svc.GetTranslationsByKeys(ctx, keys, lang)
	}

	cachedMap, ok := val.(map[string]string)
	if !ok {
		return t.svc.GetTranslationsByKeys(ctx, keys, lang)
	}

	// 找出缺少的 keys
	var missingKeys []string

	for _, k := range keys {
		if _, ok := cachedMap[k]; !ok {
			missingKeys = append(missingKeys, k)
		}
	}

	if len(missingKeys) == 0 {
		return cachedMap
	}

	// 補齊缺少的 keys，複製一份新 map 避免 race condition
	result := make(map[string]string, len(cachedMap)+len(missingKeys))
	for k, v := range cachedMap {
		result[k] = v
	}

	missData := t.svc.GetTranslationsByKeys(ctx, missingKeys, lang)
	for k, v := range missData {
		result[k] = v
	}

	// 更新快取
	t.cache.Memory.Set(cacheOption, result)

	return result
}

// 提取語系邏輯
func (t *Tool) getLang(ctx context.Context) string {
	u, err := user.GetFromContext(ctx)
	if err != nil || u == nil {
		return "zh-cn" // 預設語系
	}

	return u.Lang()
}

// GetLang 提取語系邏輯
func (t *Tool) GetLang(ctx context.Context) string {
	return t.getLang(ctx)
}

package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"grpc-demo/internal/model"
	"grpc-demo/pkg/i18nlang"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// 確保有實作工具包i18nlang.Service
var _ i18nlang.Service = (*LanguageRepository)(nil)

// LanguageRepository 語系資料層結構
type LanguageRepository struct {
	model model.LanguageModel
}

// NewLanguageRepository 建立語系資料層
func NewLanguageRepository(languageModel model.LanguageModel) *LanguageRepository {
	// 回傳語系資料層實例
	return &LanguageRepository{model: languageModel}
}

// GetI18NLanguage 實作 i18nlang.Service 介面
func (r *LanguageRepository) GetI18NLanguage(ctx context.Context, key, lang string) string {
	//	 根據 字典檔key 取得DB資料
	record, err := r.model.FindOne(ctx, key)
	if errors.Is(err, model.ErrNotFound) || errors.Is(err, sqlx.ErrNotFound) || record == nil {
		return key
	}

	// 根據語系key回傳對應的值
	return r.getTextByLang(record, lang)
}

// GetTranslationsByKeys 輸入大量key，取得字典檔翻譯
func (r *LanguageRepository) GetTranslationsByKeys(ctx context.Context, keys []string, lang string) map[string]string {
	result := make(map[string]string, len(keys))

	if len(keys) == 0 {
		return result
	}

	// 用 map 記錄所有需要查詢的 key（O(1) 查找）
	keySet := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		keySet[key] = struct{}{}
	}

	// 批次數量
	const batchSize = 500

	// 分批處理
	for i := 0; i < len(keys); i += batchSize {
		end := i + batchSize
		if end > len(keys) {
			end = len(keys)
		}

		batchKeys := keys[i:end]

		// 撈取該批次資料
		rows, err := r.model.FindByLangIndexes(ctx, batchKeys)
		if err != nil {
			continue
		}

		// 處理該批次結果
		for _, row := range rows {
			if row == nil {
				continue
			}

			text := r.getTextByLang(row, lang)
			result[row.LangIndex] = text

			// 從 keySet 中移除已找到的 key
			delete(keySet, row.LangIndex)
		}
	}

	// 補上缺失的 key
	for key := range keySet {
		result[key] = fmt.Sprintf("[%s]", key)
	}

	return result
}

// 提取語系選擇邏輯
func (r *LanguageRepository) getTextByLang(row *model.Language, lang string) string {
	switch strings.ToLower(lang) {
	case "zh_tw", "zh-tw", "zh-hant", "zh-hant-tw", "tw":
		return row.Zh_Tw
	case "zh_cn", "zh-cn", "zh-hans", "cn":
		return row.Zh_Cn
	case "ja":
		return row.Ja
	case "th":
		return row.Th
	case "vi":
		return row.Vi
	case "ko":
		return row.Ko
	case "km":
		return row.Km
	case "lo":
		return row.Lo
	case "es":
		return row.Es
	case "ug":
		return row.Ug
	case "id":
		return row.Id
	default:
		return row.En
	}
}

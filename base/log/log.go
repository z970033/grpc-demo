package log

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"runtime/debug"
	"time"

	"github.com/zeromicro/go-zero/core/logc"
)

const (
	// EncryptKey 是用於 AES 加密的密鑰
	EncryptKey = "pdWE1CDH9ehSvcjqwy88SaMD116VjnnQ"
	encryptIV  = "JiWH876etlHaS8IP"
)

type (
	// Entry log的介面
	Entry interface {
		GetType() string
		GetTimestamp() time.Time
		SetDuration(d float64)
	}

	// BaseLogEntry log的基本架構
	BaseLogEntry struct {
		Type        string    // log 類型
		Content     string    // 內容
		Timestamp   time.Time // 發生時間點
		DurationSec float64   // 所花費的時間 (秒)
	}

	// DBEntry 定義DB log的結構
	DBEntry struct {
		BaseLogEntry
		Dsn    string // 原始連線字串
		Rows   int64  // 查詢筆數或影響筆數
		Caller string // 呼叫位置
	}

	// RedisEntry 定義Redis log的結構
	RedisEntry struct {
		BaseLogEntry
		Endpoint string // redis的連線位置 (ex: 127.0.0.1:6379)
		DB       int    // redis使用的DB索引
		Caller   string // 呼叫位置
	}

	// APIEntry 定義API log的結構
	APIEntry struct {
		BaseLogEntry
		Name    string            // api名稱
		URL     string            // 請求網址
		Status  int               // http 狀態
		Param   string            // 帶入參數
		Caller  string            // 呼叫位置
		Headers map[string]string // 送出的 header
	}

	// ---- Context 管理 ----
	logKey       struct{}
	autoTraceKey struct{} // 流線自動記錄開關
)

// GetType 取得log的類型
func (b *BaseLogEntry) GetType() string { return b.Type }

// GetTimestamp 取得log的時間
func (b *BaseLogEntry) GetTimestamp() time.Time { return b.Timestamp }

// SetDuration 設定log的時間差
func (b *BaseLogEntry) SetDuration(d float64) { b.DurationSec = d }

// WithLogCollector 會在 context 中建立一個用來收集 log 的容器
func WithLogCollector(ctx context.Context) context.Context {
	return context.WithValue(ctx, logKey{}, &[]Entry{})
}

// WithAutoTrace 開啟自動流線記錄（api、redis、db 核心使用）
func WithAutoTrace(ctx context.Context) context.Context {
	return context.WithValue(ctx, autoTraceKey{}, true)
}

// IsAutoTrace 是否開啟自動流線記錄
func IsAutoTrace(ctx context.Context) bool {
	v, ok := ctx.Value(autoTraceKey{}).(bool)
	return ok && v
}

// AddLog 將新的 log 寫入 context 的收集器中
func AddLog(ctx context.Context, entry Entry) {
	if ctx != nil {
		if logs, ok := ctx.Value(logKey{}).(*[]Entry); ok {
			*logs = append(*logs, entry)
		}
	} else {
		logc.Error(context.Background(), "AddLog: ctx is nil, called from:")
		debug.PrintStack()
	}
}

// GetLogs 從 context 中取得目前已收集的所有 log
func GetLogs(ctx context.Context) []Entry {
	if logs, ok := ctx.Value(logKey{}).(*[]Entry); ok {
		return *logs
	}

	return nil
}

// AddInfoLog 新增一筆 Info 類型的 log 到 context 的收集器中
// 同時計算與上一筆 Info log 之間的時間差（單位為秒）。
// 若時間差非常小（小於 1 微秒），則會自動視為 0。
func AddInfoLog(ctx context.Context, msg string) {
	now := time.Now()

	entry := &BaseLogEntry{
		Type:      "Info",
		Content:   msg,
		Timestamp: now,
	}

	// 嘗試找上一個 Info log
	if logs, ok := ctx.Value(logKey{}).(*[]Entry); ok {
		for i := len(*logs) - 1; i >= 0; i-- {
			prev := (*logs)[i]
			if prev.GetType() == "Info" {
				diff := now.Sub(prev.GetTimestamp()).Seconds() // float64 秒

				// 如果太小，直接設為 0，避免出現科學記號如 9.12e-7
				if diff < 1e-6 { // 1 微秒以下
					diff = 0
				}

				entry.SetDuration(diff)

				break
			}
		}
	}

	AddLog(ctx, entry)
}

// EncryptData 使用 AES-CBC 模式進行加密，並回傳 Base64 編碼字串
// 線上測試工具對接參考：https://www.devglan.com/online-tools/aes-encryption-decryption
func EncryptData(data string, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	blockSize := block.BlockSize()
	padLen := blockSize - len(data)%blockSize
	padded := append([]byte(data), bytes.Repeat([]byte{byte(padLen)}, padLen)...)

	ciphertext := make([]byte, len(padded))

	iv := []byte(encryptIV)

	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext, padded)

	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

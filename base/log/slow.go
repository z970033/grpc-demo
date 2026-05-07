package log

import (
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/logx"
)

type (
	slowLogKey struct{}

	// BaseSlowLogEntry log的基本架構
	BaseSlowLogEntry struct {
		Type    string // log 類型
		Content string // 內容
	}

	slowLogEntry interface {
	}

	// APISlowLogEntry 定義了 API 專用的慢日誌結構
	APISlowLogEntry struct {
		BaseSlowLogEntry
		Name   string
		Method string
		URL    string
		Params string
	}

	// RedisSlowLogEntry 定義了 Redis 專用的慢日誌結構
	RedisSlowLogEntry struct {
		BaseSlowLogEntry
		Endpoint string
		DB       int
		Cmd      string
	}
)

// WithSlowLogThreshold 設定此次請求的 slow log 閾值
func WithSlowLogThreshold(ctx context.Context, threshold time.Duration) context.Context {
	return context.WithValue(ctx, slowLogKey{}, threshold)
}

// GetSlowLogThreshold 取得 slow log 閾值
// 有設定吃 ctx，沒設定吃預設值
func GetSlowLogThreshold(ctx context.Context, defaultThreshold time.Duration) time.Duration {
	if v, ok := ctx.Value(slowLogKey{}).(time.Duration); ok && v > 0 {
		return v
	}

	return defaultThreshold
}

// AddSlowLog 紀錄慢日誌
func AddSlowLog(ctx context.Context, entry slowLogEntry) {
	logc.Sloww(ctx, "",
		logx.Field("info", entry),
	)
}

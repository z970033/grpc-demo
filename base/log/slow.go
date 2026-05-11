package log

import (
	"context"
	"runtime"
	"time"

	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/logx"
)

type (
	slowLogKey struct{}

	slowLogMap map[string]time.Duration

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

	// DBSlowLogEntry 定義了 DB 專用的慢日誌結構
	DBSlowLogEntry struct {
		BaseSlowLogEntry
		SQL string
		DNS string
	}
)

// WithSlowLogThreshold 設定此次請求的 slow log 閾值
func WithSlowLogThreshold(ctx context.Context, name string, threshold time.Duration) context.Context {
	m, ok := ctx.Value(slowLogKey{}).(slowLogMap)
	if !ok {
		m = make(slowLogMap)
	}

	// 複製一份，避免修改原始 map 造成 race condition
	newMap := make(slowLogMap, len(m)+1)
	for k, v := range m {
		newMap[k] = v
	}

	newMap[name] = threshold

	return context.WithValue(ctx, slowLogKey{}, newMap)
}

// WithDBSlowLogThreshold 為「當前呼叫的函式」設定專屬的慢日誌門檻
func WithDBSlowLogThreshold(ctx context.Context, threshold time.Duration) context.Context {
	// 取得呼叫方的 func name 當 key
	pc, _, _, ok := runtime.Caller(1)
	if !ok {
		return ctx
	}

	funcName := runtime.FuncForPC(pc).Name()

	return WithSlowLogThreshold(ctx, funcName, threshold)
}

// GetSlowLogThreshold 取得 slow log 閾值
// 有設定吃 ctx，沒設定吃預設值
func GetSlowLogThreshold(ctx context.Context, name string, defaultThreshold time.Duration) time.Duration {
	if m, ok := ctx.Value(slowLogKey{}).(slowLogMap); ok {
		if v, ok := m[name]; ok && v > 0 {
			return v
		}
	}

	return defaultThreshold
}

// AddSlowLog 紀錄慢日誌
func AddSlowLog(ctx context.Context, entry slowLogEntry) {
	logc.Sloww(ctx, "",
		logx.Field("info", entry),
	)
}

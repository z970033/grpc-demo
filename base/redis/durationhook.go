package redis

import (
	"context"
	"fmt"
	"grpc-demo/base/log"
	"net"
	"runtime"
	"strings"
	"time"

	red "github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/timex"
)

type durationHook struct {
	endpoint      string
	db            int
	source        redisRole
	slowThreshold time.Duration
}

func newDurationHook(endpoint string, db int, source redisRole, threshold time.Duration) *durationHook {
	return &durationHook{
		endpoint:      endpoint,
		db:            db,
		source:        source,
		slowThreshold: threshold,
	}
}

func (h durationHook) DialHook(next red.DialHook) red.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		conn, err := next(ctx, network, addr)
		if err != nil {
			// 只有連線失敗才印 log
			logc.Errorf(ctx, "[Redis CONNECT ERROR] err=%v", err)
		}

		return conn, err
	}
}

func (h durationHook) ProcessHook(next red.ProcessHook) red.ProcessHook {
	return func(ctx context.Context, cmd red.Cmder) error {
		start := timex.Now()

		err := next(ctx, cmd)

		duration := timex.Since(start)

		cmds := []red.Cmder{cmd}

		// 檢查是否超過慢日誌門檻
		h.addSlowLog(ctx, cmds, duration)

		h.logRedis(ctx, cmds, duration, 6)

		// 共用錯誤紀錄
		logRedisErrors(ctx, cmds)

		return err
	}
}

func (h durationHook) ProcessPipelineHook(next red.ProcessPipelineHook) red.ProcessPipelineHook {
	return func(ctx context.Context, cmds []red.Cmder) error {
		if len(cmds) == 0 {
			return next(ctx, cmds)
		}

		start := timex.Now()

		err := next(ctx, cmds)

		duration := timex.Since(start)

		// 檢查是否超過慢日誌門檻
		h.addSlowLog(ctx, cmds, duration)

		h.logRedis(ctx, cmds, duration, 5)

		// 共用錯誤紀錄
		logRedisErrors(ctx, cmds)

		return err
	}
}

func (h durationHook) logRedis(ctx context.Context, cmds []red.Cmder, duration time.Duration, skip int) {
	// 未開啟自動流線記錄，跳過所有計算
	if !log.IsAutoTrace(ctx) {
		return
	}

	if len(cmds) == 0 {
		return
	}

	// 忽略清單
	ignored := map[string]struct{}{
		"SELECT": {},
		"CLIENT": {},
		"PING":   {},
		"HELLO":  {},
	}

	filtered := make([]red.Cmder, 0, len(cmds))

	for _, cmd := range cmds {
		if _, skip := ignored[strings.ToUpper(cmd.Name())]; skip {
			continue
		}

		filtered = append(filtered, cmd)
	}

	if len(filtered) == 0 {
		return
	}

	content := filterCmds(filtered)

	_, file, line, ok := runtime.Caller(skip)
	caller := "unknown:0"

	if ok {
		caller = fmt.Sprintf("%s:%d", file, line)
	}

	entry := &log.RedisEntry{
		BaseLogEntry: log.BaseLogEntry{
			Type:        "Redis",
			Content:     content,
			Timestamp:   time.Now(),
			DurationSec: duration.Seconds(),
		},
		Endpoint: fmt.Sprintf("%s(%s)", h.endpoint, h.source),
		DB:       h.db,
		Caller:   caller,
	}

	log.AddLog(ctx, entry)
}

func (h *durationHook) addSlowLog(ctx context.Context, cmds []red.Cmder, duration time.Duration) {
	// 檢查是否超過慢日誌門檻
	if h.slowThreshold > 0 && duration >= h.slowThreshold {
		slowEntry := log.RedisSlowLogEntry{
			BaseSlowLogEntry: log.BaseSlowLogEntry{
				Type: "Redis",
				Content: fmt.Sprintf("耗時: %.3fs (閾值: %.3fs)",
					duration.Seconds(), h.slowThreshold.Seconds()),
			},
			Endpoint: fmt.Sprintf("%s(%s)", h.endpoint, h.source),
			DB:       h.db,
			Cmd:      filterCmds(cmds),
		}

		log.AddSlowLog(ctx, slowEntry)
	}
}

func logRedisErrors(ctx context.Context, cmds []red.Cmder) {
	for _, cmd := range cmds {
		if cmd.Err() != nil && cmd.Err() != red.Nil {
			logc.Errorf(ctx, "[Redis ERROR] cmd=%s err=%v", cmd.String(), cmd.Err())
		}
	}
}

// filterCmds 過濾掉忽略清單中的指令，並回傳格式化後的內容字串。
func filterCmds(cmds []red.Cmder) string {
	if len(cmds) == 0 {
		return ""
	}

	// 格式化輸出內容
	if len(cmds) == 1 {
		return cmds[0].String()
	}

	cmdStrings := make([]string, 0, len(cmds))

	for _, cmd := range cmds {
		cmdStrings = append(cmdStrings, cmd.String())
	}

	return fmt.Sprintf("pipeline(%d cmds): %s", len(cmds), strings.Join(cmdStrings, ", "))
}

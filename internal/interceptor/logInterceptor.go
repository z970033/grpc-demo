package interceptor

import (
	"context"
	"grpc-demo/base/log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

var (
	whitePaths     map[string]bool
	whitePathsLock sync.RWMutex
	lastLoadTime   time.Time
)

// const whiteAPIListFile = "/whiteApiList.txt"
const whiteAPIListFile = "/Users/yuan_tsai/go/src/demo-grpc-gateway/1.25/admin/whiteApiList.txt"

// LoggingInterceptor log攔截器
func LoggingInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		// 建立 log collector
		ctx = log.WithLogCollector(ctx)

		// 检查 metadata
		md, ok := ctx.Value(MetadataKey).(metadata.MD)

		shouldLog := false

		// 從 ctx 取出 metadata
		var from string

		if ok {
			vals := md.Get("x-from")
			if len(vals) > 0 {
				from = vals[0]
			}
		}

		if from == "gateway" {
			paths := getWhitePaths(whiteAPIListFile)
			// ---------- 1. 檢查 path 白名單 ----------
			if vals := md.Get("gateway-path"); len(vals) > 0 {
				reqPath := vals[0]
				if paths[reqPath] {
					shouldLog = true
				}
			}

			// ---------- 2. 檢查 POST ----------
			if !shouldLog {
				if vals := md.Get("gateway-method"); len(vals) > 0 && strings.EqualFold(vals[0], http.MethodPost) {
					shouldLog = true
				}
			}

			// ---------- 3. 檢查 cookie ----------
			if !shouldLog && getCookieValue(md, "cmsLogSwitch") == "MjAyNGNtcw" {
				shouldLog = true
			}
		} else {
			shouldLog = true
		}

		// 呼叫下一層
		resp, err = handler(ctx, req)

		logs := log.GetLogs(ctx)
		logc.Infow(ctx, "roytest",
			logx.Field("flow", logs),
		)

		// 最後才紀錄log
		if shouldLog {
			logc.Infow(ctx, "",
				logx.Field("from", from),
				logx.Field("method", info.FullMethod),
				logx.Field("req", req),
				logx.Field("metadata", md),
				logx.Field("flow", logs),
			)
		}

		return resp, err
	}
}

func getWhitePaths(file string) map[string]bool {
	whitePathsLock.RLock()

	if time.Since(lastLoadTime) < 1*time.Minute && whitePaths != nil {
		defer whitePathsLock.RUnlock()
		return whitePaths
	}

	whitePathsLock.RUnlock()

	// 檢查檔案是否存在
	if _, err := os.Stat(file); os.IsNotExist(err) {
		return map[string]bool{} // 檔案不存在 → 回傳空
	}

	// 重新讀取
	data, err := os.ReadFile(file)
	if err != nil {
		// 讀檔失敗 → 回傳目前快取 (或空 map)
		return whitePaths
	}

	tmp := make(map[string]bool)
	lines := strings.Split(string(data), "\n")

	for _, line := range lines {
		path := strings.TrimSpace(line)
		if path != "" {
			tmp[path] = true
		}
	}

	// 更新快取
	whitePathsLock.Lock()

	whitePaths = tmp
	lastLoadTime = time.Now()

	whitePathsLock.Unlock()

	return whitePaths
}

func getCookieValue(md metadata.MD, key string) string {
	vals := md.Get("x-gw-cookie")
	if len(vals) == 0 {
		return ""
	}

	cookies := strings.Split(vals[0], ";")
	for _, c := range cookies {
		kv := strings.SplitN(strings.TrimSpace(c), "=", 2)
		if len(kv) == 2 && kv[0] == key {
			return kv[1]
		}
	}

	return ""
}

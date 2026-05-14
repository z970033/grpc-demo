package interceptor

import (
	"context"
	"grpc-demo/base/log"
	"grpc-demo/pkg/metax"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
)

var (
	whitePaths     map[string]bool
	whitePathsLock sync.RWMutex
	lastLoadTime   time.Time
)

const whiteAPIListFile = "/whiteApiList.txt"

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
		md := metax.FromContext(ctx)

		autoTraceLog := false

		// 從 ctx 取出 metadata
		from := md.GetXFrom()

		if from == "gateway" {
			paths := getWhitePaths(whiteAPIListFile)
			// ---------- 1. 檢查 path 白名單 ----------
			reqPath := md.GetGatewayHeader("path")
			if reqPath != "" && paths[reqPath] {
				autoTraceLog = true
			}

			// ---------- 2. 檢查 POST ----------
			if !autoTraceLog {
				reqMethod := md.GetGatewayHeader("method")
				if strings.EqualFold(reqMethod, http.MethodPost) {
					autoTraceLog = true
				}
			}

			// ---------- 3. 檢查 cookie ----------
			if !autoTraceLog && md.Cookie("cmsLogSwitch") == "MjAyNGNtcw" {
				autoTraceLog = true
			}
		} else {
			autoTraceLog = true
		}

		if autoTraceLog {
			ctx = log.WithAutoTrace(ctx)
		}

		// 呼叫下一層
		resp, err = handler(ctx, req)

		// 只要判斷有沒有資料就好
		if logs := log.GetLogs(ctx); logs != nil {
			logc.Infow(ctx, "",
				logx.Field("from", from),
				logx.Field("method", info.FullMethod),
				logx.Field("req", req),
				logx.Field("metadata", md.Raw()),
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

package main

import (
	"flag"
	"fmt"
	"runtime/debug"

	"grpc-demo/internal/config"
	"grpc-demo/internal/interceptor"
	demoserviceServer "grpc-demo/internal/server/demoservice/ctlag"
	"grpc-demo/internal/svc"
	"grpc-demo/pb/demo/ctlag"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/core/stat"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/demo.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.DemoConfig
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	ctx := svc.NewDemoServiceContext(c)

	// 設定統計報告上報器為 nil
	// 意思是關閉 go-zero 的統計收集與上報功能
	stat.SetReporter(nil)

	// 關閉 SQL log
	sqlx.DisableStmtLog()

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		ctlag.RegisterDemoServiceServer(grpcServer, demoserviceServer.NewDemoServiceServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})

	// 檢查 Metadata ＆ 阻擋非法請求
	s.AddUnaryInterceptors(interceptor.MetadataCheckInterceptor())
	// log 初始化
	s.AddUnaryInterceptors(interceptor.LoggingInterceptor())
	// 回傳 API資料
	s.AddUnaryInterceptors(interceptor.ReturnInterceptor())

	defer s.Stop()

	fmt.Printf("Starting rpc server at %s (go-zero %s)...\n", c.ListenOn, getGoZeroVersion())
	s.Start()
}

// 取得當前 go-zero 版本
func getGoZeroVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if dep.Path == "github.com/zeromicro/go-zero" {
				return dep.Version
			}
		}
	}

	return "unknown"
}

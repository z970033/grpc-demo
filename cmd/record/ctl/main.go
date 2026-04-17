package main

import (
	"flag"
	"fmt"
	"os"

	"grpc-demo/base/notice"
	"grpc-demo/internal/config"
	"grpc-demo/internal/interceptor"
	recordserviceServer "grpc-demo/internal/server/recordservice/ctl"
	"grpc-demo/internal/svc"
	"grpc-demo/pb/record/ctl"
	"grpc-demo/pkg/cmdx"
	"grpc-demo/pkg/env"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/core/stat"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// 初始化環境
	env.Init()

	// 自動依環境拼 config 路徑
	defaultConfig := fmt.Sprintf("etc/%s/record.yaml", env.Get())

	// 仍允許 -f 覆蓋
	configFile := flag.String("f", defaultConfig, "config file")

	flag.Parse()

	// 共用 YAML
	commonFiles := []string{
		*configFile,
		fmt.Sprintf("etc/%s/db.yaml", env.Get()),
		fmt.Sprintf("etc/%s/api.yaml", env.Get()),
		fmt.Sprintf("etc/%s/redis.yaml", env.Get()),
	}

	// 合併成暫存檔
	tmpFile, err := cmdx.MergeYAML(commonFiles...)
	if err != nil {
		panic(fmt.Errorf("merge YAML failed: %w", err))
	}
	defer os.Remove(tmpFile) // 用完就刪

	var c config.RecordConfig
	conf.MustLoad(tmpFile, &c, conf.UseEnv())
	ctx := svc.NewRecordServiceContext(c)

	// 設定統計報告上報器為 nil
	// 意思是關閉 go-zero 的統計收集與上報功能
	stat.SetReporter(nil)

	// 關閉 SQL log
	sqlx.DisableStmtLog()

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		ctl.RegisterRecordServiceServer(grpcServer, recordserviceServer.NewRecordServiceServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})

	// 設定通知用的專案名稱
	notice.SetProjectName("grpc-demo - common")

	// 攔截器
	s.AddUnaryInterceptors(
		// 檢查 Metadata & 阻擋非法請求
		interceptor.MetadataCheckInterceptor(),
		// 檢查 Source & 阻擋來源錯誤請求
		interceptor.SourceCheckInterceptor(cmdx.GetSource()),
		// log 初始化
		interceptor.LoggingInterceptor(),
		// 回傳 API資料
		interceptor.ReturnInterceptor(ctx.I18nLangTool),
		// 驗證使用者
		interceptor.AuthInterceptor(),
	)

	defer s.Stop()

	fmt.Printf("Starting rpc server at %s (go-zero %s)...\n", c.ListenOn, cmdx.GetGoZeroVersion())
	s.Start()
}

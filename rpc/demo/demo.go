package main

import (
	"flag"
	"fmt"

	"grpc-demo/rpc/demo/internal/config"
	"grpc-demo/rpc/demo/internal/interceptor"
	demoServer "grpc-demo/rpc/demo/internal/server/demo"
	"grpc-demo/rpc/demo/internal/svc"
	__ "grpc-demo/rpc/demo/pd"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/demo.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		__.RegisterDemoServer(grpcServer, demoServer.NewDemoServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})

	// ❗️新增returnInterceptor攔截器
	s.AddUnaryInterceptors(interceptor.ReturnInterceptor())

	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}

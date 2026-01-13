package interceptor

import (
	"context"
	"errors"
	"grpc-demo/base/notice"
	"grpc-demo/pkg/cmdx"
	"grpc-demo/pkg/metax"

	"google.golang.org/grpc"
)

// SourceCheckInterceptor 來源確認
func SourceCheckInterceptor(name cmdx.SourceName) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		_ *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		md := metax.FromContext(ctx)

		if !md.HasMetadata() {
			return nil, errors.New("service not supported")
		}

		sorue := md.Header("soure")

		if sorue != string(name) {
			notice.Warning.Send(context.Background(), "攔截器 - 來源檢查", "預期："+string(name)+"，實際："+sorue)
			return nil, errors.New("soure not supported")
		}

		// 繼續呼叫下一層 handler
		return handler(ctx, req)
	}
}

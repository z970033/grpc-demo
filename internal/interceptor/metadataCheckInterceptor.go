package interceptor

import (
	"context"
	"errors"
	"grpc-demo/pkg/metax"

	"google.golang.org/grpc"
)

// MetadataCheckInterceptor 檢查是否有 metadata
func MetadataCheckInterceptor() grpc.UnaryServerInterceptor {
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

		// 檢查 x-from，必須是 gateway 或 grpcurl
		from := md.GetXFrom()

		if from != "gateway" && from != "grpcurl" {
			return nil, errors.New("service not supported")
		}

		// 繼續呼叫下一層 handler
		return handler(ctx, req)
	}
}

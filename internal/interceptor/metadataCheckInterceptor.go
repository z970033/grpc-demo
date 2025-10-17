package interceptor

import (
	"context"
	"errors"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type ctxKey string

// MetadataKey 定義 Metadata 的key
const MetadataKey ctxKey = "grpc-metadata"

// MetadataCheckInterceptor 檢查是否有 metadata
func MetadataCheckInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		_ *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok || len(md) == 0 {
			return nil, errors.New("service not supported")
		}

		// 檢查 x-from，必須是 gateway 或 grpcurl
		if vals := md.Get("x-from"); len(vals) == 0 || (vals[0] != "gateway" && vals[0] != "grpcurl") {
			return nil, errors.New("service not supported")
		}

		// 把 metadata 放進新的 context
		newCtx := context.WithValue(ctx, MetadataKey, md)

		// 繼續呼叫下一層 handler
		return handler(newCtx, req)
	}
}

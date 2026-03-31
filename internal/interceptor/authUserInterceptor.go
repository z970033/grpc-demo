package interceptor

import (
	"context"
	"grpc-demo/pkg/metax"
	"grpc-demo/pkg/user"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// AuthInterceptor 身份驗證攔截器
func AuthInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		_ *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		md := metax.FromContext(ctx)

		if !md.HasMetadata() {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		// 目前先統一塞入 blissey 帶入的資訊
		u := user.New(
			md.Header("id"),
			md.Header("name"),
			md.Header("level"),
			md.Header("lang"),
			md.Header("ip"),
		)

		// 塞進 context（每個 request 獨立）
		ctx = context.WithValue(ctx, user.CtxKey, u)

		return handler(ctx, req)
	}
}

// MemAuthInterceptor  客端身份驗證攔截器
func MemAuthInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		_ *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		md := metax.FromContext(ctx)

		if !md.HasMetadata() {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}
		// 目前先統一塞入 blissey 帶入的資訊
		u := user.New(
			md.Header("id"),
			md.Header("name"),
			md.Header("level"),
			md.Header("lang"),
			md.Header("ip"),
		)

		// 塞進 context（每個 request 獨立）
		ctx = context.WithValue(ctx, user.CtxKey, u)

		return handler(ctx, req)
	}
}

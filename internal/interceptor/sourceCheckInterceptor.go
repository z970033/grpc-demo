package interceptor

import (
	"context"
	"errors"
	"grpc-demo/base/notice"
	"grpc-demo/pkg/metax"

	"google.golang.org/grpc"
)

const (
	// Ctl 控端
	Ctl SourceName = "ctl"
	// Ag 管端
	Ag SourceName = "ag"
	// Mem 客端
	Mem SourceName = "mem"
	// Common 全端共用
	Common SourceName = "common"
	// Internal 內部
	Internal SourceName = "internal"
	// Ctlag 控管端
	Ctlag SourceName = "ctlag"
)

type (
	// SourceName 來源名稱
	SourceName string
)

// SourceCheckInterceptor 來源確認
func SourceCheckInterceptor(name SourceName) grpc.UnaryServerInterceptor {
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
			notice.Warning.Send(ctx, "攔截器 - 來源檢查", "預期："+string(name)+"，實際："+sorue)
			return nil, errors.New("soure not supported")
		}

		// 繼續呼叫下一層 handler
		return handler(ctx, req)
	}
}

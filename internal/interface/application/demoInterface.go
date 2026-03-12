package application

import (
	"context"
	"grpc-demo/internal/domain/demo"
	provider "grpc-demo/internal/interface"
)

// DemoService 介面宣告
type DemoService interface {
	provider.Permission
	CallrServiceTest(ctx context.Context, data demo.Query) (string, error)
}

package application

import (
	"context"
	"grpc-demo/internal/domain/demo"
)

// DemoService 介面宣告
type DemoService interface {
	CallrServiceTest(ctx context.Context, data demo.Query) (string, error)
}

package repository

import (
	"context"
	"grpc-demo/internal/domain/demo"
	"grpc-demo/internal/external/acc"
)

// DemoRepository 介面宣告
type DemoRepository interface {
	Demo(ctx context.Context, id uint64) error
	DemoData(ctx context.Context, data demo.Query) (any, error)
	GetHallList(ctx context.Context) ([]acc.HallInfo, error)
}

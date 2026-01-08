package application

import (
	"context"
	"fmt"
	"grpc-demo/base/log"
	"grpc-demo/internal/domain/demo"
	"grpc-demo/internal/interface/application"
	"grpc-demo/internal/interface/repository"
)

type (
	demoServierImpl struct {
		repo repository.DemoRepository
	}
)

var _ application.DemoService = (*demoServierImpl)(nil)

// NewDemoServier 建立並回傳一個新的 DemoService 實例
func NewDemoServier(repo repository.DemoRepository) application.DemoService {
	return &demoServierImpl{repo: repo}
}

func (ds *demoServierImpl) CallrServiceTest(ctx context.Context, data demo.Query) (string, error) {
	log.AddInfoLog(ctx, "service 測試")

	if _, err := ds.repo.DemoData(ctx, data); err != nil {
		return "", fmt.Errorf("demo failed: %w", err)
	}

	if _, err := ds.repo.GetHallList(ctx); err != nil {
		return "", fmt.Errorf("getHallList failed: %w", err)
	}

	return "aaa", nil
}

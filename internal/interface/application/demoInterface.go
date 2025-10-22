package application

import "context"

// DemoService 介面宣告
type DemoService interface {
	CallrServiceTest(ctx context.Context) (string, error)
}

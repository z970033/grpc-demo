package repository

import "context"

// DemoRepository 介面宣告
type DemoRepository interface {
	Demo(ctx context.Context, id uint64) error
	DemoData(ctx context.Context, id uint64) (any, error)
	GetUserSession(ctx context.Context, userID int) (string, error)
}

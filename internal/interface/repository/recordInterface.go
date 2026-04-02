package repository

import (
	"context"
	recordDomain "grpc-demo/internal/domain/record"
	"grpc-demo/internal/external/acc"
)

// RecordRepository 操作記錄
type RecordRepository interface {
	// GetRecordMain 取操作記錄主資料
	GetRecordMain(ctx context.Context, in *recordDomain.GetRecordInput) ([]*recordDomain.Main, error)

	// CountMainRecords 計算main數量
	CountMainRecords(ctx context.Context, in *recordDomain.GetRecordInput) (int64, error)

	// GetRecordSub 取操作記錄子資料
	GetRecordSub(ctx context.Context, ids []uint64) ([]*recordDomain.Sub, error)

	// SetRecordMain 寫入操作記錄主資料
	SetRecordMain(ctx context.Context, recordData *recordDomain.Main) (uint64, error)

	// SetRecordSub 寫入操作記錄子資料
	SetRecordSub(ctx context.Context, recordData *recordDomain.Sub) error

	// GetUser 取得使用者資訊
	GetUser(ctx context.Context, id uint64) (acc.UserInfo, error)

	// GetUsers 取得使用者資訊
	GetUsers(ctx context.Context, ids []uint64) ([]acc.UserInfo, error)

	// GetTopAg 取得最高管理者
	GetTopAg(ctx context.Context, ids []uint64) ([]uint64, error)
}

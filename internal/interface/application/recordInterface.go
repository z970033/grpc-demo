package application

import (
	"context"
	recordDomain "grpc-demo/internal/domain/record"
)

// RecordService 操作記錄
type RecordService interface {
	// GetBase 取的操作記錄基本字典檔資訊
	GetBase(
		ctx context.Context,
		translations map[string]string,
	) *recordDomain.Base

	// GetRecord 操作記錄取得
	GetRecord(
		ctx context.Context,
		recordInput *recordDomain.GetRecordInput,
		translations map[string]string,
	) (*recordDomain.GetRecordOutput, error)

	// SetRecordByUser 操作記錄寫入寫入操作人
	SetRecordByUser(
		ctx context.Context,
		recordInput *recordDomain.SetRecordMain,
		recordSub []*recordDomain.SetRecordSub,
	) error

	// ValidateFuncID 驗證功能頁籤 ID 是否有效
	ValidateFuncID(funcID uint64) bool

	// GetAllDirectories 取得所有已註冊模組的字典檔清單
	GetAllDirectories() []string
}

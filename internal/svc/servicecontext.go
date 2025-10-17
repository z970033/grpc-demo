package svc

import "grpc-demo/internal/config"

// ServiceContext 定義服務的上下文結構
type ServiceContext struct {
	Config config.Config // 服務的設定資訊
}

// NewServiceContext 建立並回傳 ServiceContext 實例
//
//nolint:gocritic // go-zero 預設設計，安全可忽略 hugeParam
func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config: c,
	}
}

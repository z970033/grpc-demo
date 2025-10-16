package svc

import "grpc-demo/internal/config"

type ServiceContext struct {
	Config config.Config
}

//nolint:gocritic // go-zero 預設設計，安全可忽略 hugeParam
func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config: c,
	}
}

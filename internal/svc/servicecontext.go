package svc

import (
	"grpc-demo/base/sqlx"
	"grpc-demo/internal/config"
	repoInterface "grpc-demo/internal/interface/repository"
	"grpc-demo/internal/model"
	"grpc-demo/internal/repository"
)

// ServiceContext 定義服務的上下文結構
type ServiceContext struct {
	Config   config.Config // 服務的設定資訊
	DemoRepo repoInterface.DemoRepository
}

// NewServiceContext 建立並回傳 ServiceContext 實例
//
//nolint:gocritic // go-zero 預設設計，安全可忽略 hugeParam
func NewServiceContext(c config.Config) *ServiceContext {
	// 建立Mysql資料庫連線 & 包裝
	commissionDBConn := sqlx.NewBaseMysqlConn(c.DataBase.CommissionM).WithSlave(c.DataBase.CommissionS)

	// 只建立slave
	// commissionDBConn := sqlx.NewBaseMysqlSlaveConn(c.DataBase.CommissionS)

	// 建立Model
	agCommRoundModel := model.NewAgCommRoundModel(commissionDBConn)

	// 初始化 Repository
	demoRepo := repository.NewDemoRepository(agCommRoundModel)

	return &ServiceContext{
		Config:   c,
		DemoRepo: demoRepo,
	}
}

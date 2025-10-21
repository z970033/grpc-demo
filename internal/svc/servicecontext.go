package svc

import (
	"grpc-demo/base/redis"
	"grpc-demo/base/sqlx"
	"grpc-demo/internal/config"
	"grpc-demo/internal/external"
	repoInterface "grpc-demo/internal/interface/repository"
	"grpc-demo/internal/model"
	"grpc-demo/internal/repository"
	"grpc-demo/pkg/i18nlang"
)

type (
	// ServiceContext 定義服務的上下文結構
	ServiceContext struct {
		Config       config.Config // 服務的設定資訊
		DemoRepo     repoInterface.DemoRepository
		Redis        *RedisGroup
		API          *APIGroup
		I18nLangTool *i18nlang.Tool // 提供給 logic 層的字典檔工具
	}

	// RedisGroup redis群組
	RedisGroup struct {
		Feedback redis.MSConn
		Local    redis.MSConn
	}

	// APIGroup API群組
	APIGroup struct {
		Durian *external.DurianClient
	}
)

// NewServiceContext 建立並回傳 ServiceContext 實例
//
//nolint:gocritic // go-zero 預設設計，安全可忽略 hugeParam
func NewServiceContext(c config.Config) *ServiceContext {
	// 建立bbCommon資料庫連線 & 包裝
	bbCommonDBConn := sqlx.NewBaseMysqlConn(c.DataBase.BbCommonM).WithSlave(c.DataBase.BbCommonS)

	// 建立 bbCommon Model
	bbCommonModel := model.NewLanguageModel(bbCommonDBConn)

	// 初始化 Repository 實作 i18nlang.Service
	i18nRepo := repository.NewLanguageRepository(bbCommonModel)

	// 建立Mysql資料庫連線 & 包裝
	commissionDBConn := sqlx.NewBaseMysqlConn(c.DataBase.CommissionM).WithSlave(c.DataBase.CommissionS)

	// 只建立slave
	// commissionDBConn := sqlx.NewBaseMysqlSlaveConn(c.DataBase.CommissionS)

	// 建立Model
	agCommRoundModel := model.NewAgCommRoundModel(commissionDBConn)

	// 初始化 Repository
	demoRepo := repository.NewDemoRepository(agCommRoundModel)

	// 初始化 Redis 群組
	redisGroup := &RedisGroup{
		Feedback: redis.BaseMustNewRedis(c.RedisCfg.FeedbackM),
		Local:    redis.BaseMustNewRedis(c.RedisCfg.LocalM).WithSlave(c.RedisCfg.LocalM),
		// 只建立slave
		// Local: redis.BaseMustNewRedis(c.RedisCfg.LocalM),
	}

	// 初始化 API 群組
	apiGroup := &APIGroup{
		Durian: external.NewDurianClient(c.API.Durian),
	}

	return &ServiceContext{
		Config:       c,
		DemoRepo:     demoRepo,
		Redis:        redisGroup,
		API:          apiGroup,
		I18nLangTool: i18nlang.New(i18nRepo), // 將 Service 注入到 i18nlang 工具
	}
}

package svc

import (
	"context"
	"grpc-demo/base/cache"
	"grpc-demo/base/notice"
	"grpc-demo/base/redis"
	"grpc-demo/base/sqlx"
	"grpc-demo/internal/application"
	"grpc-demo/internal/config"
	"grpc-demo/internal/external/acc"
	appInterace "grpc-demo/internal/interface/application"
	"grpc-demo/internal/model"
	"grpc-demo/internal/repository"
	"grpc-demo/pkg/i18nlang"

	"github.com/maypok86/otter/v2"
	"github.com/zeromicro/go-zero/core/logc"
)

type (
	// DemoServiceContext 定義服務的上下文結構
	DemoServiceContext struct {
		Config       config.DemoConfig // 服務的設定資訊
		DemoService  appInterace.DemoService
		I18nLangTool *i18nlang.Tool // 提供給 logic 層的字典檔工具
		CacheManager *cache.Manager
	}

	// RedisGroup redis群組
	RedisGroup struct {
		Feedback redis.MSConn
		Local    redis.MSConn
	}
)

// NewDemoServiceContext 建立並回傳 ServiceContext 實例
//
//nolint:gocritic // go-zero 預設設計，安全可忽略 hugeParam
func NewDemoServiceContext(c config.DemoConfig) *DemoServiceContext {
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

	// 初始化 Redis
	feedbackRedis := redis.BaseMustNewRedis(c.RedisCfg.FeedbackM).WithSlave(c.RedisCfg.FeedbackM)
	telegramRedis := redis.BaseMustNewRedis(c.RedisCfg.TelegramM)

	// 初始化 API
	accAPI := acc.NewClient(c.API.Acc)

	// 初始化 Repository
	demoRepo := repository.NewDemoRepository(agCommRoundModel, feedbackRedis, accAPI)

	// 初始化 Service
	demoService := application.NewDemoServier(demoRepo)

	// 初始化 Telegram 通知
	notice.Init(notice.NewRedisPublisher(telegramRedis))

	memory := otter.Must(&otter.Options[string, *cache.OtterItem]{
		// MaximumWeight: 100 * 1024 * 1024,
		MaximumSize:      100,
		ExpiryCalculator: cache.ExpiryCalculator{},
		OnDeletion: func(entry otter.DeletionEvent[string, *cache.OtterItem]) {
			logc.Infof(context.Background(), "key=%s 被刪除，原因=%s\n", entry.Key, entry.Cause)
		},
	})

	cacheManager := cache.NewManager().WithMemory(cache.NewMemory(memory))

	return &DemoServiceContext{
		Config:       c,
		DemoService:  demoService,
		I18nLangTool: i18nlang.New(i18nRepo), // 將 Service 注入到 i18nlang 工具
		CacheManager: cacheManager,
	}
}

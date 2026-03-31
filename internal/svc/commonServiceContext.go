package svc

import (
	"grpc-demo/base/sqlx"
	"grpc-demo/internal/application"
	"grpc-demo/internal/config"

	domainDemoRecord "grpc-demo/internal/domain/demorecord"
	domainStruct "grpc-demo/internal/domain/record"
	"grpc-demo/internal/external/acc"
	appInterace "grpc-demo/internal/interface/application"
	"grpc-demo/internal/model"
	"grpc-demo/internal/repository"
	"grpc-demo/pkg/i18nlang"
	"grpc-demo/pkg/validation"
)

type (
	// CommonServiceContext 定義服務的上下文結構
	CommonServiceContext struct {
		Config        config.CommonConfig // 服務的設定資訊
		I18nLangTool  *i18nlang.Tool      // 提供給 logic 層的字典檔工具
		Validator     validation.Engine   // 參數驗證器
		RecordService appInterace.RecordService
	}
)

// NewCommonServiceContext 建立並回傳 CommonServiceContext 實例
//
//nolint:gocritic // go-zero 預設設計，安全可忽略 hugeParam
func NewCommonServiceContext(c config.CommonConfig) *CommonServiceContext {
	csMemDBConn := sqlx.NewBaseMysqlConn(c.DataBase.CsMemM).WithSlave(c.DataBase.CsMemS)

	// 操作記錄 DI
	message2ManagementRecordMainModel := model.NewMessage2ManagementRecordMainModel(csMemDBConn)
	message2ManagementRecordSubModel := model.NewMessage2ManagementRecordSubModel(csMemDBConn)
	recordionRepository := repository.NewRecordionRepository(acc.NewClient(c.API.Acc), message2ManagementRecordMainModel, message2ManagementRecordSubModel)

	// 其他Domain 注入設定檔地方
	configProviders := []domainStruct.SetListProvider{
		&domainDemoRecord.RecordConfigProvider{},
	}

	// 在初始化時注入處理器（可載入多個 Processor，支援多模組擴展）
	recordService := application.NewRecordService(
		recordionRepository,
		// 批量注入 SetListProvider（操作記錄設定列表）
		application.WithSetListProviders(configProviders...),
	)

	return &CommonServiceContext{
		Config:        c,
		I18nLangTool:  i18nlang.New(repository.NewLanguageRepository(model.NewLanguageModel(sqlx.NewBaseMysqlSlaveConn(c.DataBase.BbCommonS)))),
		Validator:     validation.New(),
		RecordService: recordService,
	}
}

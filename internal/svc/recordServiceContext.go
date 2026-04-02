package svc

import (
	"grpc-demo/base/sqlx"
	"grpc-demo/internal/application"
	"grpc-demo/internal/config"

	domainDemoRecord "grpc-demo/internal/domain/demorecord"
	domainStruct "grpc-demo/internal/domain/record"
	"grpc-demo/internal/external/acc"
	"grpc-demo/internal/external/bm"
	appInterace "grpc-demo/internal/interface/application"
	"grpc-demo/internal/model"
	"grpc-demo/internal/repository"
	"grpc-demo/pkg/i18nlang"
	"grpc-demo/pkg/validation"
)

type (
	// RecordServiceContext 定義服務的上下文結構
	RecordServiceContext struct {
		Config        config.RecordConfig // 服務的設定資訊
		I18nLangTool  *i18nlang.Tool      // 提供給 logic 層的字典檔工具
		Validator     validation.Engine   // 參數驗證器
		RecordService appInterace.RecordService
	}
)

// NewRecordServiceContext 建立並回傳 RecordServiceContext 實例
//
//nolint:gocritic // go-zero 預設設計，安全可忽略 hugeParam
func NewRecordServiceContext(c config.RecordConfig) *RecordServiceContext {
	csMemDBConn := sqlx.NewBaseMysqlConn(c.DataBase.CsMemM).WithSlave(c.DataBase.CsMemS)

	// 操作記錄 DI
	message2ManagementRecordMainModel := model.NewMessage2ManagementRecordMainModel(csMemDBConn)
	message2ManagementRecordSubModel := model.NewMessage2ManagementRecordSubModel(csMemDBConn)
	recordionRepository := repository.NewRecordionRepository(acc.NewClient(c.API.Acc), bm.NewClient(c.API.BM), message2ManagementRecordMainModel, message2ManagementRecordSubModel)

	// 其他Domain 注入設定檔地方
	configProviders := []domainStruct.SetListProvider{
		&domainStruct.DefaultConfigProvider{},
		&domainDemoRecord.RecordConfigProvider{},
	}

	// 使用 Domain 層提供的 Builder，並將依賴（例如 recordionRepository）注入進去
	// 假設您的 Repo 有實作 demorecord.DemoFetchService 需要的方法，您就可以這樣注入
	// demoRecordBuilder := domainDemoRecord.NewCustomShowBuilder(recordionRepository)

	// 在沒有完全實作介面的暫時寫法：
	demoRecordBuilder := domainDemoRecord.NewCustomShowBuilder(nil)

	// 在初始化時注入處理器（可載入多個 Processor，支援多模組擴展）
	recordService := application.NewRecordService(
		recordionRepository,
		// 批量注入 SetListProvider（操作記錄設定列表）
		application.WithSetListProviders(configProviders...),
		// 注入客製化的 NodeBuilder，直接引用 Struct 方法
		application.WithCustomNodeBuilder(domainStruct.CustomShowStyle, demoRecordBuilder.Build),
	)

	return &RecordServiceContext{
		Config:        c,
		I18nLangTool:  i18nlang.New(repository.NewLanguageRepository(model.NewLanguageModel(sqlx.NewBaseMysqlSlaveConn(c.DataBase.BbCommonS)))),
		Validator:     validation.New(),
		RecordService: recordService,
	}
}

package repository

import (
	"context"
	repoInterface "grpc-demo/internal/interface/repository"

	"grpc-demo/internal/model"
)

var _ repoInterface.DemoRepository = (*demoRepositoryImpl)(nil)

type demoRepositoryImpl struct {
	agCommRoundModel model.AgCommRoundModel
}

// NewDemoRepository 建立並回傳 DemoRepository 實例
func NewDemoRepository(agCommRoundModel model.AgCommRoundModel) repoInterface.DemoRepository {
	return &demoRepositoryImpl{
		agCommRoundModel: agCommRoundModel,
	}
}

// Demo 執行示範操作，目前只呼叫 model 中的 FindOne 方法
func (r *demoRepositoryImpl) Demo(ctx context.Context, id uint64) error {
	// 呼叫 model 內的方法取得 ID 為 1 的資料，並檢查錯誤
	//nolint:wrapcheck // demo用所以不做錯誤處理
	if _, err := r.agCommRoundModel.FindOne(ctx, id); err != nil {
		return err
	}

	return nil
}

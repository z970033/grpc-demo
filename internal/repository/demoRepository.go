package repository

import (
	"context"
	"errors"
	"fmt"
	"grpc-demo/internal/domain/demo"
	"grpc-demo/internal/external/acc"
	repoInterface "grpc-demo/internal/interface/repository"

	"grpc-demo/base/redis"
	"grpc-demo/internal/model"
)

var _ repoInterface.DemoRepository = (*demoRepositoryImpl)(nil)

type demoRepositoryImpl struct {
	agCommRoundModel model.AgCommRoundModel
	feedbackRedis    redis.MSConn
	accAPI           *acc.Client
}

// NewDemoRepository 建立並回傳 DemoRepository 實例
func NewDemoRepository(agCommRoundModel model.AgCommRoundModel, feedbackRedis redis.MSConn, accAPI *acc.Client) repoInterface.DemoRepository {
	return &demoRepositoryImpl{
		agCommRoundModel: agCommRoundModel,
		feedbackRedis:    feedbackRedis,
		accAPI:           accAPI,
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

// DemoData 範例：先查 Redis -> 若 miss 則查 DB
func (r *demoRepositoryImpl) DemoData(ctx context.Context, query demo.Query) (any, error) {
	cacheKey := fmt.Sprintf("round:%d", query.TID)

	// 查 Redis
	if val, err := r.feedbackRedis.GetCtx(ctx, cacheKey); err == nil && val != "" {
		return val, nil
	}

	if query.TID < 0 {
		return nil, errors.New("invalid TID")
	}

	id := uint64(query.TID)
	// 查 DB
	data, err := r.agCommRoundModel.FindOne(ctx, id)
	if err != nil {
		//nolint:wrapcheck // 我需要保留原始錯誤以供上層判斷
		return nil, err
	}

	// 寫回 Redis
	if err := r.feedbackRedis.SetCtx(ctx, cacheKey, data.Currency); err != nil {
		return nil, fmt.Errorf("feedbackRedis set failed: %w", err)
	}

	return data, nil
}

// GetHallList 取得啟用的廳主列表
func (r *demoRepositoryImpl) GetHallList(ctx context.Context) ([]acc.HallInfo, error) {
	enable := true

	hallList, err := r.accAPI.GetHallList(ctx, acc.HallListQuery{
		Enable: &enable,
	})
	if err != nil {
		return nil, err
	}

	return hallList, nil
}

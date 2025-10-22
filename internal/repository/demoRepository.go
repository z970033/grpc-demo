package repository

import (
	"context"
	"fmt"
	repoInterface "grpc-demo/internal/interface/repository"

	"grpc-demo/base/redis"
	"grpc-demo/internal/external"
	"grpc-demo/internal/model"
)

var _ repoInterface.DemoRepository = (*demoRepositoryImpl)(nil)

type demoRepositoryImpl struct {
	agCommRoundModel model.AgCommRoundModel
	feedbackRedis    redis.MSConn
	durianAPI        *external.DurianClient
}

// NewDemoRepository 建立並回傳 DemoRepository 實例
func NewDemoRepository(agCommRoundModel model.AgCommRoundModel, feedbackRedis redis.MSConn, durianAPI *external.DurianClient) repoInterface.DemoRepository {
	return &demoRepositoryImpl{
		agCommRoundModel: agCommRoundModel,
		feedbackRedis:    feedbackRedis,
		durianAPI:        durianAPI,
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
func (r *demoRepositoryImpl) DemoData(ctx context.Context, id uint64) (any, error) {
	cacheKey := fmt.Sprintf("round:%d", id)

	// 查 Redis
	if val, err := r.feedbackRedis.GetCtx(ctx, cacheKey); err == nil && val != "" {
		return val, nil
	}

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

// GetUserSession 範例：呼叫外部 API
func (r *demoRepositoryImpl) GetUserSession(ctx context.Context, userID int) (string, error) {
	session, err := r.durianAPI.GetSessionByUserID(ctx, userID)
	if err != nil {
		//nolint:wrapcheck // 我需要保留原始錯誤以供上層判斷
		return "", err
	}

	return session, nil
}

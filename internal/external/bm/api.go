package bm

import (
	"context"
	"fmt"
	"grpc-demo/base/api"
)

type (
	// Client 是封裝 api.BaseClient 的外部服務客戶端，用於與 Acc 系統進行互動
	Client struct {
		*api.BaseClient
	}
	// DomainLobbyQuery 取廳主遊戲開關 API 查詢條件
	DomainLobbyQuery struct {
		HallID int
	}

	// CtlPermissionQuery 控端取權限條件
	CtlPermissionQuery struct {
		UserID string
		Name   string
	}
)

var _ api.Client = (*Client)(nil)

// NewClient 建立一個新的 Client 實例，並初始化預設 Header
//
//nolint:gocritic // cfg 為設定檔，刻意使用值傳遞以避免修改
func NewClient(cfg api.BaseAPIConf) *Client {
	base := api.NewBase(cfg)

	bm := &Client{BaseClient: base}

	return bm
}

// GetTopAg 回傳最高管理者
func (bm *Client) GetTopAg(ctx context.Context, q []uint64) ([]uint64, error) {
	path := "/hex/top_manager"

	query := map[string]any{
		"users": q,
	}

	// 呼叫封裝的 GET
	resp, reqErr := bm.Get(ctx, path, query)
	if reqErr != nil {
		return nil, fmt.Errorf("request failed: %w", reqErr)
	}

	var out baseResp[[]uint64]

	err := bm.CheckResponse(resp, &out)
	if err != nil {
		return nil, err
	}

	return out.Data, nil
}

package acc

import (
	"context"
	"fmt"
	"grpc-demo/base/api"
	"grpc-demo/pkg/apperr"
	"strconv"
)

type (
	// Client 是封裝 api.BaseClient 的外部服務客戶端，用於與 Acc 系統進行互動
	Client struct {
		*api.BaseClient
	}

	// HallListQuery 取得 廳主列表的 API 查詢條件
	HallListQuery struct {
		Enable   *bool
		Payway   *int64
		Category *int64
	}
)

var _ api.Client = (*Client)(nil)

// NewClient 建立一個新的 Client 實例，並初始化預設 Header
//
//nolint:gocritic // cfg 為設定檔，刻意使用值傳遞以避免修改
func NewClient(cfg api.BaseAPIConf) *Client {
	base := api.NewBase(cfg)

	acc := &Client{BaseClient: base}

	return acc
}

// GetHallList 取廳主列表
func (acc *Client) GetHallList(ctx context.Context, q HallListQuery) ([]HallInfo, error) {
	path := "/api/domain"

	query := map[string]string{}

	if q.Enable != nil {
		query["enable"] = strconv.FormatBool(*q.Enable)
	}

	// 呼叫封裝的 GET
	resp, reqErr := acc.Get(ctx, path, query)
	if reqErr != nil {
		return nil, fmt.Errorf("request failed: %w", reqErr)
	}

	var out baseResp[[]HallInfo]

	err := acc.CheckResponse(resp, &out, customErrorHandler)
	if err != nil {
		return nil, err
	}

	return out.Ret, nil
}

// customErrorHandler 自定義 共用 error handler
func customErrorHandler(body api.RespBody) error {
	return apperr.New(body.ErrCode(), body.ErrMsg())
}

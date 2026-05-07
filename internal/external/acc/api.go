package acc

import (
	"context"
	"fmt"
	"grpc-demo/base/api"
	"grpc-demo/base/log"
	"grpc-demo/internal/domain/errorcode"
	"grpc-demo/pkg/apperr"
	"net/url"
	"strconv"
	"strings"
	"time"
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

	query := map[string]any{}

	if q.Enable != nil {
		query["enable"] = strconv.FormatBool(*q.Enable)
	}

	// 單獨設定該支api slow log 閾值
	ctx = log.WithSlowLogThreshold(ctx, 1*time.Millisecond)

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
	switch body.ErrCode() {
	case errorcode.ParseACCExampleCode:
		// 回傳套用範例１：此acc回傳的code，換成指定code對應的字典檔訊息
		return apperr.TargetCode(body.ErrCode())
	case errorcode.ParseACCExampleParseCode:
		// 回傳套用範例２：此acc回傳的code，要轉換成指定code和%s替代字元訊息
		return apperr.TargetCodeParseMsg(errorcode.Example1, []any{"string1...", "string2...", "string3..."})
	}

	// 回傳套用範例３：直接回傳acc code + 預設msg (僅將acc err msg紀錄log)
	return apperr.TargetCodeReplMsg(body.ErrCode(), body.ErrMsg())
}

// GetUser 取會員ID資料
func (acc *Client) GetUser(ctx context.Context, q UserQuery) ([]UserInfo, error) {
	path := "/api/user/" + strconv.FormatUint(q.UserID, 10)

	// 要回傳的資料項目
	parts := make([]string, 0, len(q.Fields))
	for _, f := range q.Fields {
		parts = append(parts, "fields[]="+url.QueryEscape(f))
	}

	// Get url 參數串接
	queryString := strings.Join(parts, "&")

	// 呼叫封裝的 GET
	resp, reqErr := acc.GetWithQueryString(ctx, path, queryString)
	if reqErr != nil {
		return []UserInfo{}, fmt.Errorf("request failed: %w", reqErr)
	}

	var out baseResp[[]UserInfo]

	err := acc.CheckResponse(resp, &out, customErrorHandler)
	if err != nil {
		return []UserInfo{}, err
	}

	return out.Ret, nil
}

// GetUsers 回傳多個使用者資料
func (acc *Client) GetUsers(ctx context.Context, q UsersQuery) ([]UserInfo, error) {
	path := "/api/users"

	// 要回傳的資料項目
	parts := make([]string, 0, len(q.Fields))

	if len(q.UserIDs) > 0 {
		for _, f := range q.UserIDs {
			parts = append(parts, "users[]="+strconv.FormatUint(f, 10))
		}
	}

	for _, f := range q.Fields {
		parts = append(parts, "fields[]="+url.QueryEscape(f))
	}

	// Get url 參數串接
	queryString := strings.Join(parts, "&")

	// 呼叫封裝的 GET
	resp, reqErr := acc.GetWithQueryString(ctx, path, queryString)
	if reqErr != nil {
		return []UserInfo{}, fmt.Errorf("request failed: %w", reqErr)
	}

	var out baseResp[[]UserInfo]

	err := acc.CheckResponse(resp, &out, customErrorHandler)
	if err != nil {
		return []UserInfo{}, err
	}

	return out.Ret, nil
}

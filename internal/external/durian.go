package external

import (
	"context"
	"encoding/json"
	"fmt"
	"grpc-demo/base/api"
)

type (
	// DurianClient 是封裝 api.BaseClient 的外部服務客戶端，用於與 Durian 系統進行互動
	DurianClient struct {
		*api.BaseClient
	}

	// BaseResponseTest 是測試用泛型回應結構，用於解析 JSON 回應資料
	BaseResponseTest[T any] struct {
		Status  string      `json:"status"`
		Code    json.Number `json:"code"` // json.Number同時處理 string 與 number
		Message string      `json:"message"`
		Data    T           `json:"data"`
	}

	// BaseResponse 是一般回應格式，包含回傳結果與資料內容
	BaseResponse[T any] struct {
		Result string `json:"result"`
		Ret    T      `json:"ret"`
	}

	// ErrorResponse 表示當 API 回傳 result=error 時的錯誤格式
	ErrorResponse struct {
		Result  string `json:"result"`
		Code    int    `json:"code"`
		Msg     string `json:"msg"`
		Profile struct {
			ExecutionTime string `json:"execution_time"`
			ServerName    string `json:"server_name"`
		} `json:"profile"`
	}

	// --- ret 層 ---

	// SessionUser 包含使用者與 session 的資訊
	SessionUser struct {
		User    UserInfo    `json:"user"`
		Session SessionInfo `json:"session"`
	}

	// --- user 層 ---

	// UserInfo 包含使用者名稱等基本資訊
	UserInfo struct {
		Username string `json:"username"`
	}

	// --- session 層 ---

	// SessionInfo 包含 session ID
	SessionInfo struct {
		ID string `json:"id"`
	}
)

var _ api.Client = (*DurianClient)(nil)

// NewDurianClient 建立一個新的 DurianClient 實例，並初始化預設 Header
//
//nolint:gocritic // cfg 為設定檔，刻意使用值傳遞以避免修改
func NewDurianClient(cfg api.BaseAPIConf) *DurianClient {
	base := api.NewBase(cfg)
	base.SetHeader("X-Roytest", "test~~~")

	dc := &DurianClient{BaseClient: base}

	return dc
}

// GetSessionByUserID 根據使用者 ID 取得 session 資訊，並回傳 session ID、錯誤訊息
func (dc *DurianClient) GetSessionByUserID(ctx context.Context, userID int) (sessionID string, err error) {
	path := fmt.Sprintf("/api/session/user/%d", userID)

	// 呼叫封裝的 GET
	resp, reqErr := dc.Get(ctx, path, nil)
	if reqErr != nil {
		return "", fmt.Errorf("request failed: %w", reqErr)
	}

	// 先解析成 RawMessage 以判斷回傳格式
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(resp.Body(), &raw); err != nil {
		return "", fmt.Errorf("json decode failed: %w", err)
	}

	// 判斷 result 欄位
	var resultField string
	if raw["result"] != nil {
		if err := json.Unmarshal(raw["result"], &resultField); err != nil {
			return "", fmt.Errorf("decode result field failed: %w", err)
		}
	} else {
		return "", fmt.Errorf("missing result field in response")
	}

	switch resultField {
	case "ok":
		// 正常回傳
		var okResp BaseResponse[SessionUser]
		if err := json.Unmarshal(resp.Body(), &okResp); err != nil {
			return "", fmt.Errorf("decode ok response failed: %w", err)
		}

		// demo用
		dc.ResultToJSONLog(ctx, okResp)

		return okResp.Ret.Session.ID, nil

	case "error":
		// 錯誤回傳
		var errResp ErrorResponse
		if err := json.Unmarshal(resp.Body(), &errResp); err != nil {
			return "", fmt.Errorf("decode error response failed: %w", err)
		}

		// demo用
		dc.ResultToJSONLog(ctx, errResp)

		return "", fmt.Errorf("api error %d: %s", errResp.Code, errResp.Msg)

	default:
		return "", fmt.Errorf("unknown result field: %s", resultField)
	}
}

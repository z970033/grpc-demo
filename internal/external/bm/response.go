package bm

import "encoding/json"

type (
	baseResp[T any] struct {
		Result  bool        `json:"result"`
		Code    json.Number `json:"code"`
		Message string      `json:"message"`
		Data    T           `json:"data"`
	}

	// LimitHallList 限制的廳主編號
	LimitHallList []int
	// DomainLobby 取廳主遊戲開關
	DomainLobby map[string]bool

	// CtlPermission 控端權限回傳結構
	CtlPermission map[string]bool

	// AgPermission 管端權限回傳結構
	AgPermission struct {
		Name   string `json:"name"`
		Enable bool   `json:"enable"`
		Modify bool   `json:"modify"`
	}
)

// IsSuccess 判斷 API 是否成功的條件
func (r *baseResp[T]) IsSuccess() bool {
	return r.Result
}

// ErrCode 回傳 API 定義的錯誤碼
func (r *baseResp[T]) ErrCode() string {
	return r.Code.String()
}

// ErrMsg 回傳 API 回傳的錯誤訊息內容
func (r *baseResp[T]) ErrMsg() string {
	return r.Message
}

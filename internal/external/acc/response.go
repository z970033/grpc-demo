package acc

import "strconv"

type (
	baseResp[T any] struct {
		Result string `json:"result"`
		Code   int    `json:"code"`
		Msg    string `json:"msg"`
		Ret    T      `json:"ret"`
	}

	// HallInfo 廳主資訊
	HallInfo struct {
		ID        int64  `json:"id"`
		Name      string `json:"name"`
		LoginCode string `json:"login_code"`
	}

	// LevelInfo 層級資訊
	LevelInfo struct {
		ID   int64  `json:"id"`
		Name string `json:"alias"`
	}
)

// IsSuccess 判斷 API 是否成功的條件
func (r *baseResp[T]) IsSuccess() bool {
	return r.Result == "ok"
}

// ErrCode 回傳 API 定義的錯誤碼
func (r *baseResp[T]) ErrCode() string {
	return strconv.Itoa(r.Code)
}

// ErrMsg 回傳 API 回傳的錯誤訊息內容
func (r *baseResp[T]) ErrMsg() string {
	return r.Msg
}

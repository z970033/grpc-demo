package validation

import (
	"fmt"
)

// Error 封裝錯誤 code 與 msg
type Error struct {
	Code string
	Msg  string
}

// Error 回傳錯誤訊息
func (e *Error) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Msg)
}

// NewError 建立 Error
func NewError(code, msg string) error {
	return &Error{
		Code: code,
		Msg:  msg,
	}
}

// defaultErrorHandle
// ※ validation 套件的「最低保證錯誤格式」
func defaultErrorHandle(err error) error {
	msg := "參數驗證失敗" // 預設訊息

	if ve, ok := err.(Errors); ok && len(ve) > 0 {
		fe := ve[0]

		msg = fmt.Sprintf(
			"參數驗證失敗 (%s): field=%s param=%s",
			fe.Tag(),
			fe.Field(),
			fe.Param(),
		)
	}

	return NewError("999999999", msg)
}

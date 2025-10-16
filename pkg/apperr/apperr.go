// 提供「應用層錯誤」的共用結構與工具。
// 設計目標：
// 1) 在業務層用統一格式(code,msg)表達錯誤。
// 2) 在 gRPC 層轉為標準的 status + errdetails（ErrorInfo.Reason 裝業務碼）。
// 3)（可選）用 ResErrToPanic() 以「型別化 panic」快速中止流程，交由攔截器統一處理。

package apperr

import (
	"errors"
	"fmt"
	"runtime"
	"runtime/debug"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Error 「應用層錯誤」的標準格式
type Error struct {
	Code string // 錯誤代碼
	Msg  string // 錯誤訊息
	// 錯誤位置
	File string // ★新增
	Line int    // ★新增
	// ★可選：完整 stack
	Stack []byte
}

// Error 實作 error 介面；回傳訊息字串
func (e *Error) Error() string { return e.Msg }

// New 一個應用層錯誤
func New(code, msg string) error {
	_, file, line, _ := runtime.Caller(1) // 建構點上一層
	return &Error{Code: code, Msg: msg, File: file, Line: line}
}

// ResErrToPanic New 一個應用層錯誤 + panic 中斷
// 以「客制化 panic」的方式中止流程，交由攔截器 recover 後統一轉換
// ⚠️ 注意：不要在獨立 goroutine 中使用（攔截器接不到該 panic）
// ⚠️ 建議在 logic層 ~ domain 層之間使用，連線底層核心不使用
func ResErrToPanic(code, msg string) {
	_, file, line, _ := runtime.Caller(1) // 建構點上一層
	panic(Error{Code: code, Msg: msg, File: file, Line: line, Stack: debug.Stack()})
}

// ExtractHandlerErr 解析 「handler服務」 的 error code/message錯誤：
func ExtractHandlerErr(err error) (code, msg, file string, line int) {
	var e *Error
	if errors.As(err, &e) {
		return e.Code, e.Msg, e.File, e.Line
	}

	// 未取得error code msg
	return "---錯誤代碼 客製err 01---", err.Error(), "", 0
}

// ExtractOtherRPCErr 解析 「來自其他 RPC」 的 error code/message錯誤：
func ExtractOtherRPCErr(err error) (code, msg string) {
	code = "---錯誤代碼 客製err 02---"

	// 無法解析其他rpc回傳err，回傳預設
	st, ok := status.FromError(err)
	if !ok {
		return code, err.Error() // fallback
	}

	// 取其他rpc回傳的error code
	for _, d := range st.Details() {
		if ei, ok := d.(*errdetails.ErrorInfo); ok && ei.Reason != "" {
			code = ei.Reason
			break
		}
	}

	// 取其他rpc回傳的error msg
	msg = fmt.Sprintf("其他 rpc 服務連線失敗: %s", st.Message())

	return code, msg
}

// ToGrpcStatus 轉成 gRPC status -> gateway接收用
/*
  呼叫grpcurl回傳範例：
	ERROR:
	  Code: InvalidArgument
	  Message: 錯誤訊息
	  Details:
	  1)	{
	    	  "@type": "type.googleapis.com/google.rpc.ErrorInfo",
	    	  "reason": "錯誤代碼"
	    	}
*/
func ToGrpcStatus(err error, fallback codes.Code) error {
	// 若已是 gRPC status，保留rpc回傳的code/message/details
	// if st, ok := status.FromError(err); ok {
	// 	return st.Err()
	// }

	// 我們自家的 Error：帶 Reason 及 metadata(file/line)
	var e *Error
	if errors.As(err, &e) {
		// 要給gateway的錯誤資訊
		// error msg
		st := status.New(fallback, e.Msg)
		// 把 Code 塞進 ErrorInfo.Reason
		di := &errdetails.ErrorInfo{
			Reason: e.Code,
			// Metadata: map[string]string{
			// 	"file": e.File,
			// 	"line": strconv.Itoa(e.Line),
			// },
		}
		if with, werr := st.WithDetails(di); werr == nil {
			st = with
		}

		//nolint:wrapcheck // need to return grpc status directly
		return st.Err()
	}

	// 其他一般 error
	//nolint:wrapcheck // need to return grpc status directly
	return status.New(fallback, err.Error()).Err()
}

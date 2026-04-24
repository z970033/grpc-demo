// 提供「應用層錯誤」的共用結構與工具。
// 設計目標：
// 1) 在業務層用統一格式(code,msg)表達錯誤。
// 2) 在 gRPC 層轉為標準的 status + errdetails（ErrorInfo.Reason 裝業務碼）。

package apperr

import (
	"errors"
	"fmt"
	"grpc-demo/internal/domain/errorcode"
	"runtime"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Error 「應用層錯誤」的標準格式
type Error struct {
	Code string // 錯誤代碼
	Msg  string // 錯誤訊息
	// 錯誤位置
	File string // 檔案
	Line int    // 行數
	// 替代字元
	ParseString []any
	// 是否顯示外部帶入msg
	ShowMsg bool
}

// Error 實作 error 介面；回傳訊息字串
func (e *Error) Error() string { return e.Msg }

// TargetCode 回傳方式：帶入已定義error code，回傳對應的字典檔msg
func TargetCode(code string) error {
	_, file, line, _ := runtime.Caller(1) // 建構點上一層
	return &Error{Code: code, File: file, Line: line, ShowMsg: false}
}

// TargetCodeReplMsg 回傳方式：回傳error code + 預設msg (僅將acc err msg紀錄log) (套用位置ex.外單位api、帶入參數驗證)
func TargetCodeReplMsg(code, msg string, show ...bool) error {
	defaultShow := false
	if len(show) > 0 {
		defaultShow = show[0]
	}

	_, file, line, _ := runtime.Caller(1) // 建構點上一層

	return &Error{Code: code, Msg: msg, File: file, Line: line, ShowMsg: defaultShow}
}

// TargetCodeParseMsg 回傳方式：帶入要轉換%s的字串
func TargetCodeParseMsg(parseErrocode string, parseString []any) error {
	_, file, line, _ := runtime.Caller(1) // 建構點上一層
	return &Error{Code: parseErrocode, ParseString: parseString, File: file, Line: line, ShowMsg: false}
}

// ExtractOtherRPCErr 回傳方式：解析 「來自其他 RPC」 的 error code/message錯誤：
func ExtractOtherRPCErr(err error) (code, msg string) {
	code = errorcode.OtherGrpcErr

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

// New 一個應用層錯誤 (⚠️僅供攔截器流程使用)
func New(code, msg string) error {
	_, file, line, _ := runtime.Caller(1) // 建構點上一層
	return &Error{Code: code, Msg: msg, File: file, Line: line, ShowMsg: false}
}

// ExtractHandlerErr 取得錯誤相關資訊  (⚠️僅供攔截器流程使用)
func ExtractHandlerErr(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return &Error{
			Code:        e.Code,
			Msg:         e.Msg,
			File:        e.File,
			Line:        e.Line,
			ParseString: e.ParseString,
			ShowMsg:     e.ShowMsg,
		}
	}

	// 未取得error code msg
	return &Error{
		Code:        errorcode.UnErr,
		Msg:         "",
		File:        "",
		Line:        0,
		ParseString: nil,
		ShowMsg:     false,
	}
}

// ToGrpcStatus 轉成 gRPC status -> gateway接收用  (⚠️僅供攔截器流程使用)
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
	// 若是定義 Error
	var e *Error
	if errors.As(err, &e) {
		// 建立一個新的 gRPC Status
		// Message 放入錯誤訊息
		st := status.New(fallback, e.Msg)

		// error code（ex. 115200208）塞入 Reason
		di := &errdetails.ErrorInfo{
			Reason: e.Code,
		}

		// 將 error cdoe 寫入 gRPC 在錯誤中攜帶「詳細資訊（Details）」
		if with, werr := st.WithDetails(di); werr == nil {
			st = with
		}

		//nolint:wrapcheck // need to return grpc status directly
		return st.Err()
	}

	// 非自定義 or 原生 error
	//nolint:wrapcheck // need to return grpc status directly
	return status.New(fallback, err.Error()).Err()
}

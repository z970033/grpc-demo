package interceptor

import (
	"context"
	"fmt"
	"runtime/debug"

	"grpc-demo/internal/domain/errorcode"
	"grpc-demo/pkg/apperr"
	"grpc-demo/pkg/i18nlang"

	// 攔截共用錯誤回傳格式
	"github.com/zeromicro/go-zero/core/logc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
)

// ReturnInterceptor gRPC 回傳攔截器
func ReturnInterceptor(i18n *i18nlang.Tool) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		_ *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		// 客製panic、未預期panic
		defer func() {
			if r := recover(); r != nil {
				logc.Error(ctx, "Interceptor (exception) Panic 捕獲:", r, ", 詳情:\n", string(debug.Stack()))

				resp = nil
				err = apperr.ToGrpcStatus(apperr.TargetCodeReplMsg(errorcode.PanicErr, fmt.Sprintf("系統錯誤: %s", fmt.Sprint(r))), codes.Internal)
			}
		}()

		logc.Info(ctx, "進入 Interceptor")

		// 呼叫下一層
		resp, err = handler(ctx, req)

		// rpc服務 回傳了 error，統一攔截與處理
		if err != nil {
			// 取得錯誤相關資訊
			errObj := apperr.ExtractHandlerErr(err)

			resp = nil

			realMsg := ""
			if errObj.ParseString != nil {
				// %s 轉換
				realMsg = i18n.Translate(ctx, errorcode.ErrorMapping[errObj.Code], errObj.ParseString...)
			} else {
				// 找字典檔
				realMsg = i18n.Translate(ctx, errorcode.ErrorMapping[errObj.Code])
			}

			// 未撈到字典檔
			if realMsg == "" {
				// 套用：預設msg
				realMsg = i18n.Translate(ctx, "S_SYSTEM_ERROR") // 系統錯誤，請聯絡客服。

				// 若有外部帶入錯誤訊息，紀錄log
				if errObj.Msg != "" {
					logc.Error(ctx, "捕獲 error code:", errObj.Code, ", 錯誤訊息:", errObj.Msg, ", 錯誤位置:", fmt.Sprintf("%s:%d", errObj.File, errObj.Line), " 詳情:", err.Error())

					// 是否顯示外部帶入msg
					if errObj.ShowMsg {
						realMsg = errObj.Msg
					}
				}
			}

			// 錯誤返回gateway
			return nil, apperr.ToGrpcStatus(apperr.TargetCodeReplMsg(errObj.Code, realMsg), codes.InvalidArgument)
		}

		logc.Info(ctx, "退出 Interceptor")

		// 成功結果到gateway
		return resp, nil
	}
}

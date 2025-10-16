package interceptor

import (
	"context"
	"fmt"
	"runtime/debug"

	"grpc-demo/pkg/apperr"
	"grpc-demo/pkg/i18nlang"

	// 攔截共用錯誤回傳格式
	"github.com/zeromicro/go-zero/core/logc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
)

func ReturnInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		_ *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		// 取語系、並注入到ctx
		// lang := getLang(ctx)

		// 塞目前語系
		i18nlang.WithLang("tw")

		// 客製panic、未預期panic
		defer func() {
			if r := recover(); r != nil {
				// ★ 用 type switch 分流「預期性的業務中止」與「非預期系統異常」
				switch v := r.(type) {
				// 回傳：轉成 gRPC status（後續再由 gateway 轉固定 JSON）
				case apperr.Error:
					// ★ 預期的「業務中止」
					logc.Error(ctx, "Interceptor (internal) panic 捕獲  error code:", v.Code, ", 錯誤訊息:", v.Msg, ", 錯誤位置:", fmt.Sprintf("%s:%d", v.File, v.Line))

					resp = nil

					// 取字典檔DB
					// ❌ 暫不使用 ❌
					// userMsg := getI18nLang(ctx, i18nSvc, v.Msg)

					// 錯誤返回gateway
					err = apperr.ToGrpcStatus(apperr.New(v.Code, v.Msg), codes.InvalidArgument)

				default:
					// ★ 非預期錯誤 panic
					logc.Error(ctx, "Interceptor (exception) Panic 捕獲:", r, ", 詳情:\n", string(debug.Stack()))

					resp = nil

					// 錯誤返回gateway
					err = apperr.ToGrpcStatus(apperr.New("---錯誤代碼 攔截器 01---", fmt.Sprintf("系統錯誤: %s", fmt.Sprint(r))), codes.Internal)
				}
			}
		}()

		logc.Info(ctx, "進入 Interceptor")
		// ❗️❗️❗️ 如果是組合訊息 ，那其實不需要再撈db >>> 是否加上撈字典檔的開關

		// ❗把一級rpc client刪掉看看 -c =force
		// ❗引用2級rpc 是不是都只能import
		// ❗️ code review

		// 呼叫下一層
		resp, err = handler(ctx, req)

		// rpc服務 回傳了 error，統一攔截與處理
		if err != nil {
			// 紀錄LOG
			code, msg, File, Line := apperr.ExtractHandlerErr(err)
			logc.Error(ctx, "Interceptor (handler) err 捕獲:", err, ", error code:", code, ", 錯誤訊息:", msg, ", 錯誤位置:", fmt.Sprintf("%s:%d", File, Line), " 詳情:", err.Error())

			// 錯誤返回gateway
			return nil, apperr.ToGrpcStatus(apperr.New(code, msg), codes.InvalidArgument)
		}

		logc.Info(ctx, "退出 Interceptor")

		// 成功結果到gateway
		return resp, err
	}
}

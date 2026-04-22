package ctldemoservicelogic

import (
	"context"

	"grpc-demo/internal/domain/demo"
	"grpc-demo/internal/svc"
	"grpc-demo/pb/demo/ctl"

	"github.com/zeromicro/go-zero/core/logx"
)

// GetDemoDetailLogic 負責處理對應業務邏輯。
type GetDemoDetailLogic struct {
	ctx    context.Context
	svcCtx *svc.DemoServiceContext
	logx.Logger
}

// NewGetDemoDetailLogic 建立並回傳 GetDemoDetailLogic 的實例。
func NewGetDemoDetailLogic(ctx context.Context, svcCtx *svc.DemoServiceContext) *GetDemoDetailLogic {
	return &GetDemoDetailLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GetDemoDetail 取得getdemo 詳情
func (l *GetDemoDetailLogic) GetDemoDetail(in *ctl.GetDemoDetailRequest) (*ctl.GetDemoDetailResponse, error) {
	// todo: add your logic here and delete this line
	// 避免 golangci-lint 出現檢查錯誤，所以印出 in 的內容，請自行刪除
	l.Infof("Request: %+v", in)

	data := demo.Query{
		TID: in.Tid,
	}

	if _, err := l.svcCtx.DemoService.CallrServiceTest(l.ctx, data); err != nil {
		l.Error(l.ctx, err)
	}

	// 回傳錯誤訊息範例１ - 換成指定code對應的字典檔訊息
	// return nil, apperr.TargetCode(errorcode.Example0)

	// 回傳錯誤訊息範例２ - 轉換成指定code和%s替代字元訊息
	// replacements := []any{"string1...", "string2...", "string3..."}
	// return nil, apperr.TargetCodeParseMsg(errorcode.Example1, replacements)

	// 正常回傳
	return &ctl.GetDemoDetailResponse{}, nil
}

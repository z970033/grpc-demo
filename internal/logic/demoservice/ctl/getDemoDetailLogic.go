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

	// 字典檔 套用範例1 (取字典檔，並帶入error response)
	// msg := l.svcCtx.I18nLangTool.StrReplace("S_LOGIN_AGREEMENT")
	// apperr.ResErrToPanic("自行輸入錯誤代碼", msg)

	// 字典檔 套用範例2 (取字典檔＋帶入%替代字元，並帶入error response)
	// replacements := [][]string{
	//  {"%s", "%e", "%s", "%e"},         // 替代字元
	//  {"tag1", "tag2", "tag3", "tag4"}, // 替代字元
	// }
	// msg := l.svcCtx.I18nLangTool.StrReplace("S_LOTTERY_SHOW_EXPLAIN", replacements...)
	// apperr.ResErrToPanic("自行輸入錯誤代碼", msg)

	return &ctl.GetDemoDetailResponse{}, nil
}

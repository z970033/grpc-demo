package ctlagdemoservicelogic

import (
	"context"

	"grpc-demo/internal/svc"
	"grpc-demo/pb/demo/ctlag"

	"github.com/zeromicro/go-zero/core/logx"
)

// GetDemoListLogic 負責處理對應業務邏輯。
type GetDemoListLogic struct {
	ctx    context.Context
	svcCtx *svc.DemoServiceContext
	logx.Logger
}

// NewGetDemoListLogic 建立並回傳 GetDemoListLogic 的實例。
func NewGetDemoListLogic(ctx context.Context, svcCtx *svc.DemoServiceContext) *GetDemoListLogic {
	return &GetDemoListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GetDemoList 取得getdemo 列表
func (l *GetDemoListLogic) GetDemoList(in *ctlag.GetDemoListRequest) (*ctlag.GetDemoListResponse, error) {
	// todo: add your logic here and delete this line
	// 避免 golangci-lint 出現檢查錯誤，所以印出 in 的內容，請自行刪除
	l.Infof("Request: %+v", in)

	return &ctlag.GetDemoListResponse{}, nil
}

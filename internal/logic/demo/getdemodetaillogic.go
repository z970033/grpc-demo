package demologic

import (
	"context"

	"grpc-demo/internal/svc"
	__ "grpc-demo/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetDemoDetailLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetDemoDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDemoDetailLogic {
	return &GetDemoDetailLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 取得getdemo 詳情
func (l *GetDemoDetailLogic) GetDemoDetail(in *__.GetDemoDetailRequest) (*__.GetDemoDetailResponse, error) {
	// todo: add your logic here and delete this line
	// 避免 golangci-lint 出現檢查錯誤，所以印出 in 的內容，請自行刪除
	l.Infof("Request: %+v", in)

	return &__.GetDemoDetailResponse{}, nil
}

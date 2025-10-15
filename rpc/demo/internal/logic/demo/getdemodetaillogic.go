package demologic

import (
	"context"

	"grpc-demo/rpc/demo/internal/svc"
	"grpc-demo/rpc/demo/pd"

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

	return &__.GetDemoDetailResponse{}, nil
}

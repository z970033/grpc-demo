package demologic

import (
	"context"

	"grpc-demo/rpc/demo/internal/svc"
	"grpc-demo/rpc/demo/pd"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetDemoListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetDemoListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDemoListLogic {
	return &GetDemoListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 取得getdemo 列表
func (l *GetDemoListLogic) GetDemoList(in *__.GetDemoListRequest) (*__.GetDemoListResponse, error) {
	// todo: add your logic here and delete this line

	return &__.GetDemoListResponse{}, nil
}

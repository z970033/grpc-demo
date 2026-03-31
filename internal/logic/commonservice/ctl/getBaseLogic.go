package ctlcommonservicelogic

import (
	"context"

	recordDomain "grpc-demo/internal/domain/record"
	"grpc-demo/internal/svc"
	"grpc-demo/pb/common/ctl"

	"github.com/zeromicro/go-zero/core/logx"
)

// GetBaseLogic 負責處理對應業務邏輯。
type GetBaseLogic struct {
	ctx    context.Context
	svcCtx *svc.CommonServiceContext
	logx.Logger
}

// NewGetBaseLogic 建立並回傳 GetBaseLogic 的實例。
func NewGetBaseLogic(ctx context.Context, svcCtx *svc.CommonServiceContext) *GetBaseLogic {
	return &GetBaseLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GetBase 操作記錄初始資料
func (l *GetBaseLogic) GetBase(_ *ctl.GetBaseRequest) (*ctl.GetBaseResponse, error) {
	translations := l.svcCtx.I18nLangTool.GetTranslationsByKeys(l.ctx, l.svcCtx.RecordService.GetAllDirectories())

	baseData := l.svcCtx.RecordService.GetBase(l.ctx, translations)

	return &ctl.GetBaseResponse{
		Data: &ctl.RecordData{
			Directories: l.svcCtx.I18nLangTool.GetTranslationsByKeys(l.ctx, baseData.Directories),
			RecordFunc:  l.toPbOutput(baseData.RecordFunc),
			CurrentLang: l.svcCtx.I18nLangTool.GetLang(l.ctx),
			Date:        baseData.Date,
			Cdn:         baseData.CDN,
		},
	}, nil
}

// toPbOutput slice 版本
func (l *GetBaseLogic) toPbOutput(list []recordDomain.ConfigItem) []*ctl.TreeNode {
	out := make([]*ctl.TreeNode, 0, len(list))
	for _, v := range list {
		out = append(out, l.toProtoNode(v))
	}

	return out
}

// toProtoNode domain -> proto
func (l *GetBaseLogic) toProtoNode(n recordDomain.ConfigItem) *ctl.TreeNode {
	res := &ctl.TreeNode{
		Item: n.Item,
		Name: n.Name,
	}

	res.Sub = make([]*ctl.TreeNode, 0, len(n.Sub))
	for _, child := range n.Sub {
		res.Sub = append(res.Sub, l.toProtoNode(child))
	}

	return res
}

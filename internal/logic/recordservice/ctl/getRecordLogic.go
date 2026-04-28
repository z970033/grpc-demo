package ctlrecordservicelogic

import (
	"context"
	"fmt"
	"grpc-demo/base/validation"
	demorecordDomain "grpc-demo/internal/domain/demorecord"
	recordDomain "grpc-demo/internal/domain/record"
	"grpc-demo/internal/svc"
	"grpc-demo/pb/record/ctl"
	"grpc-demo/pkg/apperr"
	pkgValidation "grpc-demo/pkg/validation"
	"net"
	"unicode/utf8"

	"github.com/zeromicro/go-zero/core/logx"
)

// GetRecordLogic 取得操作記錄
type GetRecordLogic struct {
	ctx    context.Context
	svcCtx *svc.RecordServiceContext
	logx.Logger
}

// NewGetRecordLogic 建立 GetRecordLogic 實例
func NewGetRecordLogic(ctx context.Context, svcCtx *svc.RecordServiceContext) *GetRecordLogic {
	return &GetRecordLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GetRecord 取得操作記錄
func (l *GetRecordLogic) GetRecord(in *ctl.GetRecordRequest) (*ctl.GetRecordResponse, error) {
	if err := l.validate(in); err != nil {
		if ve, ok := err.(*pkgValidation.Error); ok {
			// 回傳驗證失敗error code、msg
			return nil, apperr.TargetCodeReplMsg(ve.Code, ve.Msg)
		}
	}

	translations := l.svcCtx.I18nLangTool.GetTranslationsByKeys(
		l.ctx,
		l.svcCtx.RecordService.GetAllDirectories(),
	)

	output, err := l.svcCtx.RecordService.GetRecord(
		l.ctx,
		l.pbToInput(in),
		translations,
	)
	if err != nil {
		return nil, err
	}

	// l.SetRecord()
	// l.SetRecordL()

	// 將 domain output 轉換為 proto response
	return l.toPbOutput(output), nil
}

// SetRecord 測試新增操作記錄
func (l *GetRecordLogic) SetRecord() {
	if err := l.svcCtx.RecordService.SetRecordByUser(
		l.ctx,
		&recordDomain.SetRecordMain{
			// 自行帶入參數
			HallID:     6,
			Func:       recordDomain.FuncIDDemo,
			TargetID:   1,
			Item:       demorecordDomain.ItemAdd,
			ActionType: 2,
			Content: []map[string]string{
				{demorecordDomain.ItemAdd: ""},
				{",": ""}, // 自定義區間符號
				{demorecordDomain.ItemUpdate: ""},
				{",": ""}, // 自定義區間符號
				{"自定義%s": "test2"},
			},
		},
		// 自行帶入參數
		[]*recordDomain.SetRecordSub{
			recordDomain.BuildSetRecordSub(
				"最外層取代標題",
				recordDomain.Title("一般標題",
					recordDomain.Diff("內容", "顯示文案", "顯示圖片"),
					recordDomain.ImageDiff("簡", "http://img.jpg", "http://img2.jpg"),
					recordDomain.New(demorecordDomain.ItemAdd, "new"),
					recordDomain.Diff(demorecordDomain.ItemAdd, "test", "test2"),
					recordDomain.ImageNew(demorecordDomain.ItemUpdate, "http://img2.jpg"),
					recordDomain.ImageDiff(demorecordDomain.ItemUpdate, "http://img.jpg", "http://img2.jpg"),
					recordDomain.Side(
						recordDomain.OtherRecord{
							Key: "number",
							Value: [][]recordDomain.LogSegment{
								{{Text: "1"}},
								{{Text: "2"}},
								{{Text: "3"}},
							},
						},
						recordDomain.OtherRecord{
							IsAccount: true,
							Value: [][]recordDomain.LogSegment{
								{{Text: "457594320"}},
								{{Text: "457594321"}},
								{{Text: "457594322"}},
							},
						},
					),
					demorecordDomain.CustomDemo("客製化", "test", "test2"),
				),
			),
		},
	); err != nil {
		logx.Error(err)
	}
}

// SetRecordL 測試新增操作記錄（L 版本：傳入 []LogSegment，適合帶變數或多段場景）
func (l *GetRecordLogic) SetRecordL() {
	if err := l.svcCtx.RecordService.SetRecordByUser(
		l.ctx,
		&recordDomain.SetRecordMain{
			// 自行帶入參數
			HallID:     6,
			Func:       recordDomain.FuncIDDemo,
			TargetID:   1,
			Item:       demorecordDomain.ItemAdd,
			ActionType: 2,
			Content: []map[string]string{
				{demorecordDomain.ItemAdd: ""},
				{"自定義%s": "test2"},
			},
		},
		// 自行帶入參數
		[]*recordDomain.SetRecordSub{
			recordDomain.BuildSetRecordSub(
				"最外層取代標題",
				recordDomain.TitleL(
					[]recordDomain.LogSegment{{Text: "一般標題"}},
					// 多段組合範例：Before/After 各帶兩個片段
					recordDomain.DiffL(
						[]recordDomain.LogSegment{
							{Text: "內容"},
							{Text: "內容2"},
						},
						[]recordDomain.LogSegment{{Text: "顯示文案"}},
						[]recordDomain.LogSegment{{Text: "顯示圖片"}},
					),
					recordDomain.ImageDiffL(
						[]recordDomain.LogSegment{{Text: "簡"}},
						[]recordDomain.LogSegment{{Text: "http://img.jpg"}},
						[]recordDomain.LogSegment{{Text: "http://img2.jpg"}},
					),
					// 帶變數範例：Variables 放入動態值
					recordDomain.NewL(
						[]recordDomain.LogSegment{{Text: demorecordDomain.ItemAdd}},
						[]recordDomain.LogSegment{{Text: "record.new.value", Variables: []any{"new"}}},
					),
					recordDomain.DiffL(
						[]recordDomain.LogSegment{{Text: demorecordDomain.ItemAdd}},
						[]recordDomain.LogSegment{{Text: "record.before.value", Variables: []any{"test"}}},
						[]recordDomain.LogSegment{{Text: "record.after.value", Variables: []any{"test2"}}},
					),
					recordDomain.ImageNewL(
						[]recordDomain.LogSegment{{Text: demorecordDomain.ItemUpdate}},
						[]recordDomain.LogSegment{{Text: "http://img2.jpg"}},
					),
					// 多段組合範例：用 Separator 分隔
					recordDomain.ImageDiffL(
						[]recordDomain.LogSegment{{Text: demorecordDomain.ItemUpdate}},
						[]recordDomain.LogSegment{
							{Text: "http://img.jpg"},
						},
						[]recordDomain.LogSegment{
							{Text: "http://img2.jpg"},
						},
					),
					recordDomain.Side(
						recordDomain.OtherRecord{
							Key: "number",
							Value: [][]recordDomain.LogSegment{
								{{Text: "1"}},
								{{Text: "2"}},
								{{Text: "3"}},
							},
						},
						recordDomain.OtherRecord{
							IsAccount: true,
							Value: [][]recordDomain.LogSegment{
								{{Text: "457594320"}},
								{{Text: "457594321"}},
								{{Text: "457594322"}},
							},
						},
					),
				),
			),
		},
	); err != nil {
		logx.Error(err)
	}
}

// validate 驗證輸入參數
func (l *GetRecordLogic) validate(in *ctl.GetRecordRequest) error {
	rules := []pkgValidation.Rule{
		validation.Field{
			Val:  in.StartDate,
			Name: "StartTime",
			Tag:  "required,datetime=2006-01-02",
			Msg:  "start_time 必填且格式正確",
		},
		validation.Field{
			Val:  in.Page,
			Name: "Page",
			Tag:  "required,gt=0",
			Msg:  "page 必填且大於0",
		},
		validation.Field{
			Val:  in.PageSize,
			Name: "PageSize",
			Tag:  "required,oneof=10 15 20 50 100 200", // 參數只能10,15,20,50,100,200
			Msg:  "page_size 參數只能10,15,20,50,100,200",
		},
		validation.Field{
			Val:  in.Func,
			Name: "Func",
			Tag:  "required,oneof=1 2 3", // 自行填寫該類別(預設3個類型)
			Msg:  "func 必填且大於0",
		},
	}

	if in.HallId != 0 {
		rules = append(rules, validation.Field{
			Val:  in.HallId,
			Name: "HallId",
			Tag:  "required,gt=0",
			Msg:  "hall_id 必填且大於0",
		})
	}

	if in.TargetId != 0 {
		rules = append(rules, validation.Field{
			Val:  in.TargetId,
			Name: "TargetId",
			Tag:  "required,gt=0",
			Msg:  "target_id 必填且大於0",
		})
	}

	if in.EndDate < in.StartDate {
		return fmt.Errorf("日期錯誤")
	}

	if in.Operator != "" {
		if utf8.RuneCountInString(in.Operator) > 40 {
			return fmt.Errorf("操作人超過40字元")
		}
	}

	if in.Func != 0 {
		// 透過 RecordService 驗證 FuncID 是否有效
		if !l.svcCtx.RecordService.ValidateFuncID(in.Func) {
			return fmt.Errorf("不是符合的func")
		}
	}

	if err := l.svcCtx.Validator.Fields(rules); err != nil {
		return err
	}

	if in.OperatorIp != "" {
		ip := net.ParseIP(in.OperatorIp)
		if ip == nil {
			return fmt.Errorf("ip 格式錯誤")
		}

		isIP := false
		if ip.To4() != nil {
			// 為 IPv4 格式
			isIP = true
		} else if ip.To16() != nil {
			// 為 IPv6 格式
			isIP = true
		}

		if !isIP {
			return fmt.Errorf("ip 格式錯誤")
		}
	}

	return nil
}

// toPbInput pb 轉擋
func (l *GetRecordLogic) pbToInput(in *ctl.GetRecordRequest) *recordDomain.GetRecordInput {
	return &recordDomain.GetRecordInput{
		HallID:     in.HallId,
		StartDate:  in.StartDate,
		EndDate:    in.EndDate,
		Func:       in.Func,
		Item:       in.Item,
		Operator:   in.Operator,
		OperatorIP: in.OperatorIp,
		Page:       in.Page,
		PageSize:   in.PageSize,
		TargetID:   in.TargetId,
	}
}

// toPbOutput 轉
func (l *GetRecordLogic) toPbOutput(out *recordDomain.GetRecordOutput) *ctl.GetRecordResponse {
	if out == nil {
		return nil
	}

	return &ctl.GetRecordResponse{
		Data: &ctl.GetRecordData{
			List:       l.toPbRecordItems(out.List),
			TotalCount: out.TotalCount,
		},
	}
}

// toPbRecordItems
// 將 domain 的 RecordListItem slice 轉換為 proto RecordItem slice
func (l *GetRecordLogic) toPbRecordItems(items []*recordDomain.ListItem) []*ctl.RecordItem {
	if items == nil {
		return []*ctl.RecordItem{}
	}

	result := make([]*ctl.RecordItem, 0, len(items))

	for _, item := range items {
		// 防禦式檢查，避免 panic
		if item == nil {
			continue
		}

		result = append(result, &ctl.RecordItem{
			DateTime:     item.DateTime,
			Item:         item.Item,
			Content:      item.Content,
			Exist:        item.Exist,
			OperatorName: item.OperatorName,
			OperatorRole: item.OperatorRole,
			OperatorIp:   item.OperatorIP,
			ContentSub:   l.toPbRecordContentSubs(item.DTOContentSub),
			TargetId:     item.TargetID,
			IsExpand:     item.IsExpand,
		})
	}

	return result
}

// toPbRecordContentSubs 將 domain DTOContentSub 轉換為 proto RecordContentSub
func (l *GetRecordLogic) toPbRecordContentSubs(subs []*recordDomain.DTOContentSub) []*ctl.RecordContentSub {
	if len(subs) == 0 {
		return []*ctl.RecordContentSub{}
	}

	result := make([]*ctl.RecordContentSub, 0, len(subs))

	for _, sub := range subs {
		if sub == nil {
			continue
		}

		result = append(result, &ctl.RecordContentSub{
			Title: sub.Title,
			Sub:   l.toPbRecordContentNodes(sub.Sub),
		})
	}

	return result
}

// toPbRecordContentNodes 將 domain DTOContentNode slice 轉換為 proto RecordContentNode slice
func (l *GetRecordLogic) toPbRecordContentNodes(nodes []*recordDomain.DTOContentNode) []*ctl.RecordContentNode {
	if len(nodes) == 0 {
		return []*ctl.RecordContentNode{}
	}

	result := make([]*ctl.RecordContentNode, 0, len(nodes))

	for _, node := range nodes {
		if node == nil {
			continue
		}

		result = append(result, l.toPbRecordContentNode(node))
	}

	return result
}

// toPbRecordContentNode 將單一 domain DTOContentNode 轉換為 proto RecordContentNode
func (l *GetRecordLogic) toPbRecordContentNode(node *recordDomain.DTOContentNode) *ctl.RecordContentNode {
	if node == nil {
		return nil
	}

	return &ctl.RecordContentNode{
		Style:  string(node.Style),
		Name:   node.Name,
		Before: node.Before,
		After:  node.After,
		Other:  node.Other,
		Sub:    l.toPbRecordContentNodes(node.Sub), // 遞迴轉換子節點
	}
}

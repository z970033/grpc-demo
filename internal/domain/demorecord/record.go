package demorecord

import (
	"context"
	"encoding/json"

	"grpc-demo/internal/domain/record"
)

// DemoFetchService 定義 CustomShowBuilder 需要依賴的外部資料獲取介面
// 這樣 domain 就不需要依賴具体的 repository 套件
type DemoFetchService interface {
	// 這裡可以定義您需要的任何依賴方法，例如取得 User 的資訊 或 DemoData
	// GetUser(ctx context.Context, id uint64) (acc.UserInfo, error)
}

// CustomShowBuilder 負責建構 CustomShowStyle 的節點，將跨模組的邏輯收斂於此
type CustomShowBuilder struct {
	fetcher DemoFetchService
}

// NewCustomShowBuilder 建立一個新的 CustomShowBuilder，注入所需的資料取得服務
func NewCustomShowBuilder(f DemoFetchService) *CustomShowBuilder {
	return &CustomShowBuilder{fetcher: f}
}

// Build 實作 record.NodeBuilderFunc 的簽名，處理節點繪製
func (b *CustomShowBuilder) Build(
	_ context.Context,
	content record.ContentInterface,
	directoriesBackEnd, translations map[string]string,
	translate record.TranslateFunc,
) (*record.DTOContentNode, error) {
	// [客製化邏輯]
	// 可以在這邊呼叫 b.fetcher 的方法來補齊需要的資料
	// 例如: b.fetcher.GetUser(ctx, 123)
	return &record.DTOContentNode{
		Style:  record.CustomShowStyle,
		Name:   translate(content.GetTitle(), directoriesBackEnd, translations),
		Before: translate(content.GetBefore(), directoriesBackEnd, translations),
		After:  translate(content.GetAfter(), directoriesBackEnd, translations),
		// 可以在這邊組合您要掛上去的 Other 或是其他 Sub 屬性
	}, nil
}

// init 自動登記 CustomShowStyle 的 JSON 解析器
// 只要 import demorecord 包，即可讓 record.SubContentNode.UnmarshalJSON 正確解析 DemoContent
func init() {
	// JSON 反序列化：DB 讀回時將 custom_show 的 content 解析為 DemoContent
	record.RegisterStyleResolver(record.CustomShowStyle, func(data []byte) (record.ContentInterface, error) {
		var c DemoContent
		if err := json.Unmarshal(data, &c); err != nil {
			return nil, err
		}

		return &c, nil
	})
}

// DemoContent 客製化異動專用
type DemoContent struct {
	Title  []record.LogSegment `json:"title"`
	Before []record.LogSegment `json:"before"`
	After  []record.LogSegment `json:"after"`
}

// IsRecordContent 標記為記錄內容
func (c *DemoContent) IsRecordContent() {}

// GetTitle 獲取標題
func (c *DemoContent) GetTitle() []record.LogSegment { return c.Title }

// GetBefore 獲取修改前的值
func (c *DemoContent) GetBefore() []record.LogSegment { return c.Before }

// GetAfter 獲取修改後的值
func (c *DemoContent) GetAfter() []record.LogSegment { return c.After }

// GetOther 獲取其他欄位
func (c *DemoContent) GetOther() []record.OtherRecord { return nil }

// CustomDemo 建立異動節點（簡寫：單一文字）
func CustomDemo(title, before, after string) *record.SubContentNode {
	return &record.SubContentNode{
		Style: record.CustomShowStyle,
		Content: &DemoContent{
			Title:  []record.LogSegment{{Text: title}},
			Before: []record.LogSegment{{Text: before}},
			After:  []record.LogSegment{{Text: after}},
		},
	}
}

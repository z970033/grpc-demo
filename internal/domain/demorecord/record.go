package demorecord

import (
	"encoding/json"

	"grpc-demo/internal/domain/record"
)

// init 自動登記 CustomShowStyle 的 JSON 解析器與 DTOContentNode 建構器
// 只要 import demorecord 包，即可讓 record.SubContentNode.UnmarshalJSON 正確解析 DemoContent，
// 並讓 convertSubContentToNodes 使用客製化的節點建構邏輯
func init() {
	// JSON 反序列化：DB 讀回時將 custom_show 的 content 解析為 DemoContent
	record.RegisterStyleResolver(record.CustomShowStyle, func(data []byte) (record.ContentInterface, error) {
		var c DemoContent
		if err := json.Unmarshal(data, &c); err != nil {
			return nil, err
		}

		return &c, nil
	})

	// DTOContentNode 建構：自訂 custom_show 的節點渲染邏輯
	record.RegisterNodeBuilder(record.CustomShowStyle, func(
		content record.ContentInterface,
		directoriesBackEnd, translations map[string]string,
		translate record.TranslateFunc,
	) *record.DTOContentNode {
		// 在此撰寫客製化的欄位顯示邏輯
		// 例如：額外組合格式、特殊前綴、不同欄位映射等
		return &record.DTOContentNode{
			Style:  record.CustomShowStyle,
			Name:   translate(content.GetTitle(), directoriesBackEnd, translations),
			Before: translate(content.GetBefore(), directoriesBackEnd, translations),
			After:  translate(content.GetAfter(), directoriesBackEnd, translations),
			// 可擴充：依需求加入 Sub、Other 等欄位
		}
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

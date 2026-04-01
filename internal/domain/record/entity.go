package record

import (
	"encoding/json"
	"time"
)

// Record 操作記錄
type Record struct {
	Main *Main
	Sub  []*Sub
}

// SetRecordMain 操作記錄主資訊，用於限定輸入的欄位
type SetRecordMain struct {
	HallID     uint64              // 廳主ID
	Func       uint64              // 功能頁籤
	TargetID   uint64              // 目標ID，沒有可不用寫，用於該筆操作記錄有特定目標ID做使用
	ActionType uint64              // 動作類型(1:異動, 2:新增, 3:編輯, 4:刪除)
	Item       string              // 操作項目
	Content    []map[string]string // 操作內容。Key 為字典檔 key (若無對應則直接顯示)；Value 若有值，將帶入 Key 翻譯文字的 %s 佔位符 (若無 %s 則直接顯示 Value)，若無值則僅顯示 Key 的翻譯文字
}

// Main 操作記錄主資料
type Main struct {
	ID            uint64              // 流水號
	HallID        uint64              // 廳主ID
	Func          uint64              // 功能頁籤
	TargetID      uint64              // 目標ID
	ActionType    uint64              // 動作類型(1:異動, 2:新增, 3:編輯, 4:刪除)
	OperatorID    uint64              // 操作者ID
	OperatorTier  uint64              // 操作者層級(0:控端, 1:廳主, 2:大股東, 3:股東, 4:總代理, 5:代理, 6:會員)
	Item          string              // 操作項目
	Operator      string              // 操作者
	OperatorIP    string              // 操作者IP
	OperatorLevel string              // 操作者等級(D:系統, C:控端, Ｈ:廳主端, S:廳主子帳號)
	Content       []map[string]string // 操作內容。Key 為字典檔 key (若無對應則直接顯示)；Value 若有值，將帶入 Key 翻譯文字的 %s 佔位符 (若無 %s 則直接顯示 Value)，若無值則僅顯示 Key 的翻譯文字
	CreateAt      time.Time           // 建立時間
}

// SetRecordSub 操作記錄副資訊，用於限定輸入的欄位
type SetRecordSub struct {
	Title   SubStyle        // 標題
	Content *SubContentNode // 內容
}

// BuildSetRecordSub 建立操作記錄副資訊
func BuildSetRecordSub(title string, content *SubContentNode) *SetRecordSub {
	return &SetRecordSub{
		Title: TitleStyle,
		Content: TitleL(
			[]LogSegment{{Text: title}},
			content,
		),
	}
}

// Sub 操作記錄副資料
type Sub struct {
	ID        uint64          // 流水號
	MainID    uint64          // 主表ID
	Title     string          // 標題
	Content   *SubContentNode // 內容
	CreatedAt time.Time
	UpdatedAt time.Time
}

// SubContentNode 子內容節點，第一層固定為 title style（單一物件），
// 第二層起透過 Sub 陣列遞迴展開，不限 style
type SubContentNode struct {
	Style   SubStyle          `json:"style"`         // 內容樣式，決定 Content 應解析為哪種 struct
	Content ContentInterface  `json:"content"`       // 依 Style 對應不同的 Content struct
	Sub     []*SubContentNode `json:"sub,omitempty"` // 子節點陣列，可遞迴巢狀
}

// UnmarshalJSON 自定義解析 SubContentNode，依照 Style 決定 Content 的型別
func (n *SubContentNode) UnmarshalJSON(data []byte) error {
	type Alias SubContentNode

	aux := &struct {
		Content json.RawMessage `json:"content"`
		*Alias
	}{
		Alias: (*Alias)(n),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	if aux.Content == nil || string(aux.Content) == "null" {
		return nil
	}

	switch n.Style {
	case TitleStyle:
		var c TitleContent
		if err := json.Unmarshal(aux.Content, &c); err != nil {
			return err
		}

		n.Content = &c
	case NewStyle:
		var c NewContent
		if err := json.Unmarshal(aux.Content, &c); err != nil {
			return err
		}

		n.Content = &c
	case DiffStyle:
		var c DiffContent
		if err := json.Unmarshal(aux.Content, &c); err != nil {
			return err
		}

		n.Content = &c
	case ImageNewStyle:
		var c ImageNewContent
		if err := json.Unmarshal(aux.Content, &c); err != nil {
			return err
		}

		n.Content = &c
	case ImageDiffStyle:
		var c ImageDiffContent
		if err := json.Unmarshal(aux.Content, &c); err != nil {
			return err
		}

		n.Content = &c
	case SideStyle:
		var c SideContent
		if err := json.Unmarshal(aux.Content, &c); err != nil {
			return err
		}

		n.Content = &c
	default:
		// 查詢外部登記的 custom style 解析器
		if resolver, ok := styleResolvers[n.Style]; ok {
			c, err := resolver(aux.Content)
			if err != nil {
				return err
			}

			n.Content = c
		}
	}

	return nil
}

// ContentInterface 內容介面
type ContentInterface interface {
	IsRecordContent()        // 標記為記錄內容
	GetTitle() []LogSegment  // 獲取標題
	GetBefore() []LogSegment // 獲取修改前的值
	GetAfter() []LogSegment  // 獲取修改後的值
	GetOther() []OtherRecord // 獲取其他欄位
}

// StyleResolverFunc 自訂 style 的 JSON 解析工廠函數
// 接收原始 JSON bytes，回傳對應的 ContentInterface 實例
type StyleResolverFunc func(data []byte) (ContentInterface, error)

// styleResolvers 存放外部登記的 custom style 解析器
var styleResolvers = map[SubStyle]StyleResolverFunc{}

// RegisterStyleResolver 登記一個自訂 SubStyle 的 JSON 解析器
// 通常在外部 domain package 的 init() 中呼叫，確保 import 時自動生效
func RegisterStyleResolver(style SubStyle, fn StyleResolverFunc) {
	styleResolvers[style] = fn
}

// TranslateFunc 文字翻譯輔助函數型別，由 application layer 實作並透過 callback 傳入
// 避免 domain 層直接依賴 application 的私有翻譯邏輯
type TranslateFunc func(segments []LogSegment, directoriesBackEnd, translations map[string]string) string

// NodeBuilderFunc 自訂 style 的 DTOContentNode 建構函數
// content      — 該節點的 ContentInterface 實例
// directoriesBackEnd, translations — 翻譯用字典
// translate    — application layer 提供的翻譯 callback
type NodeBuilderFunc func(
	content ContentInterface,
	directoriesBackEnd, translations map[string]string,
	translate TranslateFunc,
) *DTOContentNode

// nodeBuilders 存放外部登記的 custom style 節點建構器
var nodeBuilders = map[SubStyle]NodeBuilderFunc{}

// RegisterNodeBuilder 登記一個自訂 SubStyle 的 DTOContentNode 建構器
// 通常在外部 domain package 的 init() 中呼叫，確保 import 時自動生效
func RegisterNodeBuilder(style SubStyle, fn NodeBuilderFunc) {
	nodeBuilders[style] = fn
}

// LookupNodeBuilder 查詢已登記的節點建構器，找不到時回傳 nil
func LookupNodeBuilder(style SubStyle) NodeBuilderFunc {
	return nodeBuilders[style]
}

// TitleContent 標題專用
type TitleContent struct {
	Title []LogSegment `json:"title"`
}

// IsRecordContent 標記為記錄內容
func (c *TitleContent) IsRecordContent() {}

// GetTitle 獲取標題
func (c *TitleContent) GetTitle() []LogSegment { return c.Title }

// GetBefore 獲取修改前的值
func (c *TitleContent) GetBefore() []LogSegment { return []LogSegment{} }

// GetAfter 獲取修改後的值
func (c *TitleContent) GetAfter() []LogSegment { return []LogSegment{} }

// GetOther 獲取其他欄位
func (c *TitleContent) GetOther() []OtherRecord { return nil }

// NewContent 新增專用
type NewContent struct {
	Title []LogSegment `json:"title"`
	After []LogSegment `json:"after"`
}

// IsRecordContent 標記為記錄內容
func (c *NewContent) IsRecordContent() {}

// GetTitle 獲取標題
func (c *NewContent) GetTitle() []LogSegment { return c.Title }

// GetBefore 獲取修改前的值
func (c *NewContent) GetBefore() []LogSegment { return []LogSegment{} }

// GetAfter 獲取修改後的值
func (c *NewContent) GetAfter() []LogSegment { return c.After }

// GetOther 獲取其他欄位
func (c *NewContent) GetOther() []OtherRecord { return nil }

// DiffContent 異動專用
type DiffContent struct {
	Title  []LogSegment `json:"title"`
	Before []LogSegment `json:"before"`
	After  []LogSegment `json:"after"`
}

// IsRecordContent 標記為記錄內容
func (c *DiffContent) IsRecordContent() {}

// GetTitle 獲取標題
func (c *DiffContent) GetTitle() []LogSegment { return c.Title }

// GetBefore 獲取修改前的值
func (c *DiffContent) GetBefore() []LogSegment { return c.Before }

// GetAfter 獲取修改後的值
func (c *DiffContent) GetAfter() []LogSegment { return c.After }

// GetOther 獲取其他欄位
func (c *DiffContent) GetOther() []OtherRecord { return nil }

// ImageNewContent 圖片專用
type ImageNewContent struct {
	Title []LogSegment `json:"title"`
	After []LogSegment `json:"after"`
}

// IsRecordContent 標記為記錄內容
func (c *ImageNewContent) IsRecordContent() {}

// GetTitle 獲取標題
func (c *ImageNewContent) GetTitle() []LogSegment { return c.Title }

// GetBefore 獲取修改前的值
func (c *ImageNewContent) GetBefore() []LogSegment { return []LogSegment{} }

// GetAfter 獲取修改後的值
func (c *ImageNewContent) GetAfter() []LogSegment { return c.After }

// GetOther 獲取其他欄位
func (c *ImageNewContent) GetOther() []OtherRecord { return nil }

// ImageDiffContent 圖片專用
type ImageDiffContent struct {
	Title  []LogSegment `json:"title"`
	Before []LogSegment `json:"before"`
	After  []LogSegment `json:"after"`
}

// IsRecordContent 標記為記錄內容
func (c *ImageDiffContent) IsRecordContent() {}

// GetTitle 獲取標題
func (c *ImageDiffContent) GetTitle() []LogSegment { return c.Title }

// GetBefore 獲取修改前的值
func (c *ImageDiffContent) GetBefore() []LogSegment { return c.Before }

// GetAfter 獲取修改後的值
func (c *ImageDiffContent) GetAfter() []LogSegment { return c.After }

// GetOther 獲取其他欄位
func (c *ImageDiffContent) GetOther() []OtherRecord { return nil }

// SideContent 側邊欄專用
type SideContent struct {
	IsAccount bool          `json:"is_account"`
	Other     []OtherRecord `json:"other"`
}

// IsRecordContent 標記為記錄內容
func (c *SideContent) IsRecordContent() {}

// GetTitle 獲取標題
func (c *SideContent) GetTitle() []LogSegment { return []LogSegment{} }

// GetBefore 獲取修改前的值
func (c *SideContent) GetBefore() []LogSegment { return []LogSegment{} }

// GetAfter 獲取修改後的值
func (c *SideContent) GetAfter() []LogSegment { return []LogSegment{} }

// GetOther 獲取其他欄位
func (c *SideContent) GetOther() []OtherRecord { return c.Other }

// OtherRecord 側邊欄其他欄位
type OtherRecord struct {
	IsAccount bool           `json:"is_account"` // 用於組合為帳號格式，只能帶入userID，讀取時會去打ACCOUNTS API
	Key       string         `json:"key"`
	Value     [][]LogSegment `json:"value"`
}

// LogSegment 單一翻譯片段，用於多段組合場景
type LogSegment struct {
	Text      string `json:"text"`                // 字典檔 key
	Variables []any  `json:"variables,omitempty"` // 佔位符替換值
	Separator string `json:"separator,omitempty"` // 此片段「前方」的分隔符號（第一個片段忽略）
}

// ── 簡寫 builder（單一文字場景）─────────────────────────────────

// Title 建立標題節點（簡寫：單一文字）
func Title(text string, children ...*SubContentNode) *SubContentNode {
	return &SubContentNode{
		Style:   TitleStyle,
		Content: &TitleContent{Title: []LogSegment{{Text: text}}},
		Sub:     children,
	}
}

// New 建立新增節點（簡寫：單一文字）
func New(title, after string) *SubContentNode {
	return &SubContentNode{
		Style: NewStyle,
		Content: &NewContent{
			Title: []LogSegment{{Text: title}},
			After: []LogSegment{{Text: after}},
		},
	}
}

// Diff 建立異動節點（簡寫：單一文字）
func Diff(title, before, after string) *SubContentNode {
	return &SubContentNode{
		Style: DiffStyle,
		Content: &DiffContent{
			Title:  []LogSegment{{Text: title}},
			Before: []LogSegment{{Text: before}},
			After:  []LogSegment{{Text: after}},
		},
	}
}

// ImageNew 建立圖片新增節點（簡寫：單一文字）
func ImageNew(title, after string) *SubContentNode {
	return &SubContentNode{
		Style: ImageNewStyle,
		Content: &ImageNewContent{
			Title: []LogSegment{{Text: title}},
			After: []LogSegment{{Text: after}},
		},
	}
}

// ImageDiff 建立圖片異動節點（簡寫：單一文字）
func ImageDiff(title, before, after string) *SubContentNode {
	return &SubContentNode{
		Style: ImageDiffStyle,
		Content: &ImageDiffContent{
			Title:  []LogSegment{{Text: title}},
			Before: []LogSegment{{Text: before}},
			After:  []LogSegment{{Text: after}},
		},
	}
}

// ── 完整 builder（[]LogSegment 場景）───────────────────────────────

// TitleL 建立標題節點（完整：傳入 []LogSegment）
func TitleL(title []LogSegment, children ...*SubContentNode) *SubContentNode {
	return &SubContentNode{
		Style:   TitleStyle,
		Content: &TitleContent{Title: title},
		Sub:     children,
	}
}

// NewL 建立新增節點（完整：傳入 []LogSegment）
func NewL(title, after []LogSegment) *SubContentNode {
	return &SubContentNode{
		Style: NewStyle,
		Content: &NewContent{
			Title: title,
			After: after,
		},
	}
}

// DiffL 建立異動節點（完整：傳入 []LogSegment）
func DiffL(title, before, after []LogSegment) *SubContentNode {
	return &SubContentNode{
		Style: DiffStyle,
		Content: &DiffContent{
			Title:  title,
			Before: before,
			After:  after,
		},
	}
}

// ImageNewL 建立圖片新增節點（完整：傳入 []LogSegment）
func ImageNewL(title, after []LogSegment) *SubContentNode {
	return &SubContentNode{
		Style: ImageNewStyle,
		Content: &ImageNewContent{
			Title: title,
			After: after,
		},
	}
}

// ImageDiffL 建立圖片異動節點（完整：傳入 []LogSegment）
func ImageDiffL(title, before, after []LogSegment) *SubContentNode {
	return &SubContentNode{
		Style: ImageDiffStyle,
		Content: &ImageDiffContent{
			Title:  title,
			Before: before,
			After:  after,
		},
	}
}

// Side 建立側邊欄節點（簡寫：直接傳入 OtherRecord）
func Side(other ...OtherRecord) *SubContentNode {
	return &SubContentNode{
		Style:   SideStyle,
		Content: &SideContent{Other: other},
	}
}

// Custom 建立自定義節點
func Custom(style SubStyle, content ContentInterface) *SubContentNode {
	return &SubContentNode{
		Style:   style,
		Content: content,
	}
}

package record

import (
	"time"
)

// Base 初始回傳
type Base struct {
	Directories []string     `json:"directories"` // Directories 字典檔
	RecordFunc  []ConfigItem `json:"recordFunc"`  // RecordFunc 操作記錄功能列表
	CurrentLang []string     `json:"currentLang"` // CurrentLang 當前語系
	Date        string       `json:"date"`        // Date 現在日期(北京)
	CDN         string       `json:"cdn"`         // CDN CDN路徑
}

// GetRecordInput 取得記錄輸入
type GetRecordInput struct {
	HallID     uint64
	Func       uint64
	OperatorID uint64
	TargetID   uint64
	ActionType uint64
	// OperatorTier  uint64 // OperatorTier 操作者層級(0:控端, 1:廳主, 2:大股東, 3:股東, 4:總代理, 5:代理, 6:會員)
	Page          uint64
	PageSize      uint64
	StartDate     string
	EndDate       string
	Item          string
	Operator      string
	OperatorIP    string
	OperatorLevel string    // OperatorLevel 操作者等級(D:系統, C:控端, Ｈ:廳主端, S:廳主子帳號)
	StarTime      time.Time // CreateAt 建立時間
}

// GetRecordOutput 取得記錄輸出
type GetRecordOutput struct {
	TotalCount int64       `json:"totalCount"` // 總比數
	List       []*ListItem `json:"list"`       // 列表
}

// ListItem 每筆操作紀錄
type ListItem struct {
	DateTime      string           `json:"dateTime"`     // 操作時間
	Item          string           `json:"item"`         // 操作名稱
	Content       string           `json:"content"`      // 主要內容
	TargetID      string           `json:"targetID"`     // 目標ID
	Exist         bool             `json:"exist"`        // 是否存在
	OperatorName  string           `json:"operatorName"` // 操作者名稱
	OperatorRole  string           `json:"operatorRole"` // 操作者角色
	OperatorIP    string           `json:"operatorIP"`   // 操作者 IP
	DTOContentSub []*DTOContentSub `json:"contentSub"`   // 次分類列表
	IsExpand      bool             `json:"isExpand"`     // 是否展開(預設false)
	OperatorLevel string           `json:"-"`
	OperatorID    uint64           `json:"-"`
}

// DTOContentSub 每筆操作的次分類
type DTOContentSub struct {
	Title string            `json:"title"` // 次分類名稱
	Sub   []*DTOContentNode `json:"sub"`   // 內容節點
}

// DTOContentNode 真正的內容變更節點
type DTOContentNode struct {
	Style  SubStyle          `json:"style"`            // 變更類型
	Name   string            `json:"name"`             // 欄位名稱或標題
	Before string            `json:"before,omitempty"` // 變更前值
	After  string            `json:"after,omitempty"`  // 變更後值
	Sub    []*DTOContentNode `json:"sub,omitempty"`    // 遞迴子節點
	Other  []string          `json:"other,omitempty"`  // 其他
}

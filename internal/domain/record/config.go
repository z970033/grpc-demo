package record

// ConfigItem 設定檔
type ConfigItem struct {
	Item string       `json:"item"`
	Name string       `json:"name"`
	Sub  []ConfigItem `json:"sub,omitempty"`
}

// SetListProvider 設定列表提供者介面
// 各模組（如跑馬燈、廣告等）實作此介面，用於依賴注入操作記錄設定
type SetListProvider interface {
	// FuncID 回傳功能頁籤 ID（如 1=跑馬燈, 2=視訊大廳）
	FuncID() uint64
	// GetSetList 回傳該模組的操作記錄設定列表
	GetSetList() []ConfigItem
	// GetDirectoriesBackEnd 回傳後端字典檔比對項目（item key → directory key）
	GetDirectoriesBackEnd() map[string]string
}

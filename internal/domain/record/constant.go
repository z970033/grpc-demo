package record

import (
	"time"
)

// FuncID 功能頁籤 ID 常數
// 各模組實作 SetListProvider 時使用
const (
	FuncIDDemo uint64 = 1 // 範例
	// FuncIDXXX int = 2       // 其他模組
)

// ServiceType 服務類型
const (
	// ServiceTypeCtl 控端
	ServiceTypeCtl string = "control"
	// ServiceTypeAg 管端
	ServiceTypeAg string = "agent"
)

const (
	// DateTimeUse 日期時間規格
	DateTimeUse string = "2006-01-02 15:04:05"
	// DateUse 日期規格
	DateUse string = "2006-01-02"
)

var estLocation *time.Location

// GetESTLocation 取得美東時區 (預設使用 America/New_York)
func GetESTLocation() *time.Location {
	if estLocation != nil {
		return estLocation
	}

	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		// fallback 用 UTC（比錯誤的 EST 好）
		return time.UTC
	}

	return loc
}

// OperatorLevelType 操作者等級(D:系統, C:控端, Ｈ:廳主端, S:廳主子帳號)
const (
	OperatorLevelTypeSystem     string = "D" // 系統
	OperatorLevelTypeControl    string = "C" // 控端
	OperatorLevelTypeHall       string = "H" // 廳主端
	OperatorLevelTypeSubAccount string = "S" // 廳主子帳號
)

// ActionType 操作類型 動作類型(1:異動, 2:新增, 3:編輯, 4:刪除)
const (
	ActionTypeUpdate int64 = 1 // 異動
	ActionTypeCreate int64 = 2 // 新增
	ActionTypeEdit   int64 = 3 // 編輯
	ActionTypeDelete int64 = 4 // 刪除
)

// SubStyle 內容類型
type SubStyle string

// 預設樣式
const (
	// TitleStyle 標題樣式, 只會拿 title 做顯示
	TitleStyle SubStyle = "title"
	// NewStyle 新增樣式, 只會拿 after 做顯示
	NewStyle SubStyle = "new"

	// DiffStyle 差異樣式, before after 都有值, 顯示 before -> after
	DiffStyle SubStyle = "diff"
	// ImageNewStyle 圖片新增樣式, before after 都有值, 顯示 before -> after
	ImageNewStyle SubStyle = "image_new"
	// ImageDiffStyle 圖片異動樣式, before after 都有值, 顯示 before -> after
	ImageDiffStyle SubStyle = "image_diff"

	// SideStyle 側邊欄, 顯示 => 可按側邊欄, 顯示 key:value
	SideStyle SubStyle = "side"

	// ExistSub 當該帳號不存在做帳號已刪除使用
	ExistSub SubStyle = "exist"
)

// 自訂樣式:定義在這邊請勿重複
const (
	// CustomShowStyle 自訂樣式
	CustomShowStyle SubStyle = "custom_show"
)

// Directories 字典檔 前端使用
var Directories = []string{
	// 共用
	"S_START_DATE",         // 開始日期
	"S_END_DATE",           // 結束日期
	"S_OPERATION_OPTION",   // 操作項目
	"S_HANDLER",            // 操作者
	"S_ECD_NOT_REQUIRED",   // 非必填
	"S_TODAY_2",            // 今天
	"S_YESTERDAY_2",        // 昨天
	"S_OPERATE_CONTENT",    // 內容
	"S_ALL",                // 全部
	"S_OPERATING_TIME_EST", // 操作時間 (美東時區)
	"S_LOADING",            // 拼命載入中
	"S_FUNCTION_TAB",       // 功能頁籤
	"S_PAGE",               // 頁
	"S_LAST_DAYS",          // 近%s天
	"S_CS_SEARCH",          // 搜尋
	"S_OPTIONAL",           // 非必填
	"S_IP_EXAMPLE",         // IP輸入範例
	"S_IP_EXAMPLE_TIP",     // IPv6前4組相同會視為相同IP
	"S_START_SEARCH",       // 開始搜尋吧
	"S_OPERATOR_IP",        // 操作者ip
	"S_TOTAL_RECORDS",      // 總共 %s 筆
	"S_P_SELECT_DATE",      // 請選擇時間
	"S_WRONG_FORMAT",       // 格式錯誤
	"S_BEFORE_CHANGE_IMG",  // 換圖前
	"S_AFTER_CHANGE_IMG",   // 換圖後
}

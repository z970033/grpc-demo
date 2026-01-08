package notice

const (
	// TelegramKey Telegram相關key
	TelegramKey = "telegram:cms_msg_queue"

	// GoProcessStart 整合組 Go 重啟區
	GoProcessStart GroupName = "GoProcessStartGroup"

	// Warning PID 整合 警報器
	Warning GroupName = "WarningGroup"

	// Info PID 整合組
	Info GroupName = "InfoGroup"

	// Gm PID警報視窗
	Gm GroupName = "GmGroup"
)

type (
	// Event 通知的基礎結構
	Event struct {
		Group    string `json:"group"`    // 群組
		Project  string `json:"project"`  // 專案
		Item     string `json:"item"`     // 項目
		Function string `json:"function"` // 功能
		Message  string `json:"message"`  // 訊息
		Time     string `json:"time"`     // 當前時間
	}

	// GroupName telegram群組代號
	GroupName string
)

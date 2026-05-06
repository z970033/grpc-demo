package notice

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logc"
)

var (
	publisher Publisher
	// ProjectName 專案名稱
	ProjectName = "尚未命名的專案"
)

// Init 在啟動時呼叫一次
func Init(p Publisher) {
	publisher = p
}

// SetProjectName 設定專案名稱(專案 - 功能)
func SetProjectName(name string) {
	ProjectName = name
}

// Send 發送訊息至telegram群組
func (g GroupName) Send(ctx context.Context, function string, value any) {
	if publisher == nil {
		logc.Errorf(ctx, "[Telegram] 傳送失敗: publisher 未初始化")
		return
	}

	var message string

	// 判斷 value 的類型，並進行相應的處理
	switch v := value.(type) {
	case string:
		// 如果是字符串，直接使用
		message = v
	case []string:
		// 如果是字符串切片，可以進行相應的處理
		message = strings.Join(v, "\n")
	default:
		// 將其他類型強制轉換為字符串
		message = fmt.Sprintf("未定義的類型：%v\n內容：%v", reflect.TypeOf(v), v)
	}

	// 建立一個 UTC+8 的時區 (Seconds East of UTC: 8小時 * 3600秒)
	location := time.FixedZone("CST", 8*3600)

	// 取得該時區的當前時間，並轉為字串
	currentTime := time.Now().In(location).Format("2006-01-02 15:04:05")

	event := Event{
		Group:    string(g),
		Project:  ProjectName,
		Function: function,
		Message:  message,
		Time:     currentTime,
	}

	go func() {
		if err := publisher.Publish(ctx, &event); err != nil {
			logc.Errorf(ctx, "telegram publish failed: %v", err)
		}
	}()
}

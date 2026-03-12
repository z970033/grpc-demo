package permission

const (
	// ModuleDemo 請定義自己相關的資料
	ModuleDemo Module = "demo"
)

type (
	// Module 權限模組類型
	Module string

	// Query 取得 權限的 API 查詢條件
	Query struct {
		ID   string
		List map[Module]string
	}

	// Action 權限內容
	Action struct {
		Read bool
		Edit bool
	}

	// Config 權限相關設定
	Config struct {
		BMKey      string // BM 提供的 key
		ShowClient bool   // 前端顯示的 key
	}
)

var (
	// Module 自定義的key，ShowClient 是否回傳給客端的key
	list = map[Module]Config{
		// 範例
		ModuleDemo: {
			BMKey:      "BM - Key",
			ShowClient: true,
		},
	}

	// AllList 檢查權限列表
	AllList = map[Module]string{}

	// ClientList 回傳給前端的權限列表
	ClientList = map[Module]string{}

	// ReverseAllList 反轉 AllList Map
	ReverseAllList map[string]Module
)

func init() {
	// 初始化 AllList
	AllList = make(map[Module]string, len(list))
	// 初始化 ClientList（只包含 ShowClient=true 的）
	ClientList = make(map[Module]string)
	// 初始化 ReverseAllList
	ReverseAllList = make(map[string]Module, len(list))

	for module, config := range list {
		// 設定 AllList
		AllList[module] = config.BMKey

		// 設定 ReverseAllList
		ReverseAllList[config.BMKey] = module

		// 設定 ClientList（只包含 ShowClient=true 的）
		if config.ShowClient {
			ClientList[module] = config.BMKey
		}
	}
}

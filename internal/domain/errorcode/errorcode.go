package errorcode

// 參數驗證相關錯誤碼
var (
	// NotSetTag 未設定規則
	NotSetTag = "請自行定義錯誤代碼"
	// Required 必填
	Required = "請自行定義錯誤代碼 - 必填"
	// PermissionDenied 權限不足
	PermissionDenied = "權限不足 - 請自行定義錯誤代碼"

	// PanicErr grpc回傳相關錯誤碼: PanicErr 非預期錯誤 panic
	PanicErr = "請自行定義錯誤代碼 - 必填"
	// UnErr grpc回傳相關錯誤碼: UnErr 功能未回傳正確的error格式
	UnErr = "請自行定義錯誤代碼 - 必填"
	// OtherGrpcErr grpc回傳相關錯誤碼: OtherGrpcErr 無法解析「來自其他 RPC」 的 error code/message錯誤
	OtherGrpcErr = "請自行定義錯誤代碼 - 必填"

	// 功能項目error code - 必填 (依專案代號自行新增) (❗️以下是範例，請自行定義 常數名稱、項目code)
	Example0 = "11520050000000" // 這是對應純文字字典檔的範例
	Example1 = "11520050000001" // 這是對應有%s的字典檔的範例

	// durian api要轉調的error code - 套用純文字字典檔(依需求新增) (❗️以下是範例，請自行定義 常數名稱、項目code)
	ParseACCExampleCode      = "150010180" // 套用純文字字典檔
	ParseACCExampleParseCode = "150010181" // 套用%s轉換字串的字典檔
)

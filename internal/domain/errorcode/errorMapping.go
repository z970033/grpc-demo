package errorcode

var (
	// ErrorMapping error code 字典檔列表，若無對應字典檔則填空字串
	ErrorMapping = map[string]string{
		// 外部API error code 轉調 cms error code (❗️以下是範例，錯誤代碼 & 字典檔請自行規劃)
		"15001018000000": "S_XXXXX", // 字典檔key

		// 功能項目 error code (❗️以下是範例，錯誤代碼 & 字典檔請自行規劃)
		"11520050000000": "",                 // 無字典檔，該code回傳預設訊息
		"11520050000001": "S_BALANCEOVERMAX", // 有%s的字典檔key ex. %s年%s月%s日
	}
)

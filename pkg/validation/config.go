package validation

import "github.com/go-playground/validator/v10"

// Config 驗證器設定檔
type Config struct {
	// 自定義規則標籤
	CustomRules map[string]validator.Func
}

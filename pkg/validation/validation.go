package validation

import "github.com/go-playground/validator/v10"

// Rule 規則介面
type Rule interface {
	FieldName() string                 // 欄位名稱
	Value() interface{}                // 欄位值
	RuleName() string                  // 驗證 tag，例如 "required,email"
	CustomErrorHandle(err error) error // 可選：自定義錯誤處理，回傳 nil 表示使用預設錯誤處理
}

// New 建立引擎
func New(cfg ...*Config) Engine {
	var c *Config
	if len(cfg) > 0 && cfg[0] != nil {
		c = cfg[0]
	} else {
		c = &Config{} // 預設值
	}

	// 先註冊內建規則
	builtinRules := getBuiltinRules()

	// 合併：自訂規則會覆蓋內建規則
	if c.CustomRules == nil {
		c.CustomRules = make(map[string]validator.Func)
	}

	for tag, fn := range builtinRules {
		// 如果自訂規則中沒有這個 tag，才使用內建的
		if _, exists := c.CustomRules[tag]; !exists {
			c.CustomRules[tag] = fn
		}
	}

	return newEngine(c)
}

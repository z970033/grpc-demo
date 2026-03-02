package validation

import (
	"grpc-demo/internal/domain/errorcode"
	pkgValidation "grpc-demo/pkg/validation"
)

// Field 自定義欄位
type Field struct {
	Val  interface{} // 為實際要被驗證的值
	Name string      // 欄位名稱(做為欄位標記用，第一自須大寫)
	Tag  string      // 驗證tag
	Code string      // 自定義錯誤代碼
	Msg  string      // 自定義錯誤
}

var _ pkgValidation.Rule = (*Field)(nil)

// FieldName 回傳欄位名稱
func (f Field) FieldName() string { return f.Name }

// Value 回傳欲進行驗證的值
func (f Field) Value() interface{} { return f.Val }

// RuleName 回傳驗證規則字串(tag)
func (f Field) RuleName() string { return f.Tag }

// CustomErrorHandle 客制錯誤處理，依 tag 產生對應錯誤
func (f Field) CustomErrorHandle(err error) error {
	// 如果不是 validator 錯誤，直接返回 nil
	ve, ok := err.(pkgValidation.Errors)
	if !ok || len(ve) == 0 {
		return nil
	}

	fe := ve[0]

	// 預設 code 前綴
	var codePrefix string

	switch fe.Tag() {
	case "required":
		codePrefix = errorcode.Required
	default:
		codePrefix = errorcode.NotSetTag
	}

	// 如果 f.Code 有值，就接在後面
	code := codePrefix
	if f.Code != "" {
		code = codePrefix + f.Code
	}

	// 錯誤訊息，如果沒有自訂就用預設格式
	msg := f.Msg
	if msg == "" {
		// 參數錯誤
		msg = "S_LC_VALUE_ERROR"
	}

	return pkgValidation.NewError(code, msg)
}

// AddRuleIfNotNil 輔助函數：如果欄位有值則新增驗證規則
func AddRuleIfNotNil[T any](rules *[]pkgValidation.Rule, val *T, tag string, code *string, name ...string) {
	if val != nil && code != nil {
		rule := Field{
			Val:  *val,
			Tag:  tag,
			Code: *code,
		}

		if len(name) > 0 {
			rule.Name = name[0]
		}

		*rules = append(*rules, rule)
	}
}

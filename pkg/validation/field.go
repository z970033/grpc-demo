package validation

// Field 為最基本的驗證單位，
// 封裝一個待驗證的值與對應的驗證規則(tag)。
type Field struct {
	Name string      // 欄位名稱(做為欄位標記用，第一自須大寫)
	Val  interface{} // 為實際要被驗證的值
	Tag  string      // 為 go-playground/validator 使用的驗證規則字串，例："required,email,gt=0"
}

var _ Rule = (*Field)(nil)

// FieldName 回傳欄位名稱
func (f Field) FieldName() string { return f.Name }

// Value 回傳欲進行驗證的值
func (f Field) Value() interface{} { return f.Val }

// RuleName 回傳驗證規則字串(tag)
func (f Field) RuleName() string { return f.Tag }

// CustomErrorHandle 提供欄位層級的錯誤處理擴充點
func (f Field) CustomErrorHandle(_ error) error { return nil }

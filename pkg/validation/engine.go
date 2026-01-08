package validation

// 套件：https://pkg.go.dev/github.com/go-playground/validator/v10
// 內建驗證tag：https://github.com/go-playground/validator?tab=readme-ov-file#baked-in-validations

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

type (
	// Engine 驗證引擎
	Engine interface {
		Fields(rules []Rule) error
	}

	engine struct {
		v *validator.Validate
	}

	// Errors 是 go-playground/validator 的 ValidationErrors 型別別名
	Errors = validator.ValidationErrors
)

func newEngine(cfg *Config) *engine {
	v := validator.New(validator.WithRequiredStructEnabled())

	for tag, fn := range cfg.CustomRules {
		if err := v.RegisterValidation(tag, func(fl validator.FieldLevel) bool {
			return fn(fl)
		}); err != nil {
			panic(fmt.Sprintf("register validation for %s failed: %v", tag, err))
		}
	}

	return &engine{v: v}
}

// Fields 實際欄位驗證
func (e *engine) Fields(rules []Rule) error {
	n := len(rules)
	if n == 0 {
		return nil
	}

	structFields := make([]reflect.StructField, n)
	fieldValues := make([]reflect.Value, n)
	ruleMap := make(map[string]Rule, n)

	for i, r := range rules {
		// 使用 FieldName() 而非 F0、F1
		fieldName := r.FieldName()

		// 如果沒有提供名稱，使用預設值
		if fieldName == "" {
			fieldName = fmt.Sprintf("F%d", i)
		}

		value := r.Value()
		structFields[i] = reflect.StructField{
			Name: fieldName,
			Type: reflect.TypeOf(value),
			Tag:  reflect.StructTag(fmt.Sprintf(`validate:%q`, r.RuleName())),
		}
		fieldValues[i] = reflect.ValueOf(value)
		ruleMap[fieldName] = r
	}

	tempStructType := reflect.StructOf(structFields)
	tempStructValue := reflect.New(tempStructType).Elem()

	for i := 0; i < n; i++ {
		tempStructValue.Field(i).Set(fieldValues[i])
	}

	if err := e.v.Struct(tempStructValue.Interface()); err != nil {
		if ve, ok := err.(Errors); ok && len(ve) > 0 {
			fe := ve[0]
			fieldName := fe.StructField()

			// 如果欄位名稱包含 [，表示 map key
			if idx := strings.Index(fieldName, "["); idx != -1 {
				fieldName = fieldName[:idx] // 取得 map 欄位名，例如 "F6"
			}

			if r, exists := ruleMap[fieldName]; exists {
				if ce := r.CustomErrorHandle(err); ce != nil {
					return ce
				}
			}

			return defaultErrorHandle(err)
		}

		return defaultErrorHandle(err)
	}

	return nil
}

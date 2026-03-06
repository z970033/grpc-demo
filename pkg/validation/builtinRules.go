package validation

import (
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
)

// 支援多種日期格式
var dateFormats = []string{
	// 自訂格式
	"2006-01-02 15:04:05", // YYYY-MM-DD HH:MM:SS
	"2006-01-02 15:04",    // YYYY-MM-DD HH:MM
	"2006-01-02",          // YYYY-MM-DD
	"2006/01/02 15:04:05", // YYYY/MM/DD HH:MM:SS
	"2006/01/02 15:04",    // YYYY/MM/DD HH:MM
	"2006/01/02",          // YYYY/MM/DD

	// 內建常數
	time.RFC3339,     // 2006-01-02T15:04:05Z07:00
	time.RFC3339Nano, // 2006-01-02T15:04:05.999999999Z07:00
	time.RubyDate,    // Mon Jan 02 15:04:05 -0700 2006
	time.UnixDate,    // Mon Jan _2 15:04:05 MST 2006
	time.ANSIC,       // Mon Jan _2 15:04:05 2006
	time.RFC822,      // 02 Jan 06 15:04 MST
	time.RFC822Z,     // 02 Jan 06 15:04 -0700
	time.RFC850,      // Monday, 02-Jan-06 15:04:05 MST
	time.Kitchen,     // 3:04PM
	time.Stamp,       // Jan _2 15:04:05
	time.StampMilli,  // Jan _2 15:04:05.000
	time.StampMicro,  // Jan _2 15:04:05.000000
	time.StampNano,   // Jan _2 15:04:05.000000000
}

// getBuiltinRules 取得內建規則（不修改傳入的 Config）
func getBuiltinRules() map[string]validator.Func {
	return map[string]validator.Func{
		"dateAfter":    dateAfterValidation,
		"regex":        regex,
		"requiredKeys": requiredKeys,
		"requiredBool": requiredBool,
		// ... 其他內建規則
	}
}

// parseDateMultipleFormats 嘗試用多種格式解析字串成 time.Time
func parseDateMultipleFormats(s string) (time.Time, bool) {
	for _, f := range dateFormats {
		if t, err := time.Parse(f, s); err == nil {
			return t, true
		}
	}

	return time.Time{}, false
}

// dateAfterValidation 驗證結束日期必須晚於指定欄位的日期
func dateAfterValidation(fl validator.FieldLevel) bool {
	compareFieldName := fl.Param()

	compareField := fl.Parent().FieldByName(compareFieldName)

	if !compareField.IsValid() {
		return false
	}

	// 取得時間的共用函式
	parseTime := func(v any) (time.Time, bool) {
		switch t := v.(type) {
		case string:
			return parseDateMultipleFormats(t)
		case time.Time:
			return t, true
		default:
			return time.Time{}, false
		}
	}

	startDate, ok := parseTime(compareField.Interface())
	if !ok {
		return false
	}

	endDate, ok := parseTime(fl.Field().Interface())
	if !ok {
		return false
	}

	return endDate.After(startDate)
}

// regex 自訂函數，支援正則驗證
//
// 說明：
// 在 validator tag 中，逗號 `,` 是用來分隔多個驗證規則的。
// 如果正則裡直接使用逗號，例如 ^\d+(,\d+)*$，validator 會把逗號誤認為規則分隔符，導致解析錯誤。
// 因此，我們在 tag 裡用 `%2C` 代替逗號，
// 然後在自訂函數中把 `%2C` 替換回逗號，保證正則能正確匹配含逗號的數字列表。
// 同時這樣也保證其他沒有逗號的正則可以正常使用。
func regex(fl validator.FieldLevel) bool {
	s := fl.Field().String()
	if s == "" {
		return true // omitempty
	}

	// 從 tag 取得正則表達式
	param := fl.Param()
	if param == "" {
		return false
	}

	// 只替換 %2C → ,
	pattern := strings.ReplaceAll(param, "%2C", ",")

	re, err := regexp.Compile(pattern)
	if err != nil {
		return false
	}

	return re.MatchString(s)
}

// requiredKeys 驗證 Map 是否包含所有必填的 Key
func requiredKeys(fl validator.FieldLevel) bool {
	field := fl.Field()

	// 1. 型別檢查
	if field.Kind() != reflect.Map {
		return false
	}

	// 2. 檢查 nil
	if field.IsNil() {
		return false
	}

	// 3. 取得參數
	param := fl.Param()
	if param == "" {
		return true
	}

	requiredKeys := strings.Fields(param)
	if len(requiredKeys) == 0 {
		return true
	}

	// 4. 根據 Map Key 的型別進行比對
	mapKeyType := field.Type().Key()

	for _, rk := range requiredKeys {
		// 將字串參數轉換成對應的型別
		keyValue, err := convertStringToType(rk, mapKeyType)
		if err != nil {
			// 轉換失敗，視為驗證失敗
			return false
		}

		// 檢查 Key 是否存在
		if !field.MapIndex(keyValue).IsValid() {
			return false
		}
	}

	return true
}

// requiredBool: 驗證值是 bool 且必填
func requiredBool(fl validator.FieldLevel) bool {
	field := fl.Field()

	// 如果是指標
	if field.Kind() == reflect.Ptr {
		// 指標不能為 nil
		if field.IsNil() {
			return false
		}

		// 解引用後必須是 bool
		return field.Elem().Kind() == reflect.Bool
	}

	// 如果不是指標，直接檢查是否為 bool
	return field.Kind() == reflect.Bool
}

// convertStringToType 將字串轉換成目標型別的 reflect.Value
func convertStringToType(str string, targetType reflect.Type) (reflect.Value, error) {
	switch targetType.Kind() {
	case reflect.String:
		return reflect.ValueOf(str), nil

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		i, err := strconv.ParseInt(str, 10, 64)
		if err != nil {
			return reflect.Value{}, err
		}

		// 轉換成目標型別
		val := reflect.New(targetType).Elem()
		val.SetInt(i)

		return val, nil

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		u, err := strconv.ParseUint(str, 10, 64)
		if err != nil {
			return reflect.Value{}, err
		}

		val := reflect.New(targetType).Elem()
		val.SetUint(u)

		return val, nil

	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(str, 64)
		if err != nil {
			return reflect.Value{}, err
		}

		val := reflect.New(targetType).Elem()
		val.SetFloat(f)

		return val, nil

	case reflect.Bool:
		b, err := strconv.ParseBool(str)
		if err != nil {
			return reflect.Value{}, err
		}

		return reflect.ValueOf(b), nil

	default:
		// 不支援的型別
		return reflect.Value{}, strconv.ErrSyntax
	}
}

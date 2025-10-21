package repository

import (
	"context"
	"errors"
	"strings"

	"grpc-demo/internal/model"
	"grpc-demo/pkg/i18nlang"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// 確保有實作工具包i18nlang.Service
var _ i18nlang.Service = (*LanguageRepository)(nil)

// LanguageRepository 語系資料層結構
type LanguageRepository struct {
	model model.LanguageModel
}

// NewLanguageRepository 建立語系資料層
func NewLanguageRepository(languageModel model.LanguageModel) *LanguageRepository {
	// 回傳語系資料層實例
	return &LanguageRepository{model: languageModel}
}

// GetI18NLanguage 實作 i18nlang.Service 介面
func (r *LanguageRepository) GetI18NLanguage(ctx context.Context, key, lang string) string {
	//	 根據 字典檔key 取得DB資料
	record, err := r.model.FindOne(ctx, key)
	if errors.Is(err, model.ErrNotFound) || errors.Is(err, sqlx.ErrNotFound) || record == nil {
		return key
	}

	//	 根據語系key回傳對應的值
	switch strings.ToLower(lang) {
	case "zh_tw", "zh-tw", "zh-hant", "zh-hant-tw", "tw":
		return record.Zh_Tw
	case "zh_cn", "zh-cn", "zh-hans", "cn":
		return record.Zh_Cn
	case "ja":
		return record.Ja
	case "th":
		return record.Th
	case "vi":
		return record.Vi
	case "ko":
		return record.Ko
	case "km":
		return record.Km
	case "lo":
		return record.Lo
	case "es":
		return record.Es
	case "ug":
		return record.Ug
	case "id":
		return record.Id
	default:
		return record.En
	}
}

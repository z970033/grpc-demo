package model

import (
	"context"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/core/stringx"
)

var _ LanguageModel = (*customLanguageModel)(nil)

var (
	// 移除 LangGroup、UpTime
	languageRowsWithoutGroupAndTime = strings.Join(stringx.Remove(languageFieldNames, "`LangGroup`", "`UpTime`"), ",")
)

type (
	// LanguageModel is an interface to be customized, add more methods here,
	// and implement the added methods in customLanguageModel.
	LanguageModel interface {
		languageModel
		withSession(session sqlx.Session) LanguageModel
		FindByLangIndexes(ctx context.Context, langIndexes []string) ([]*Language, error)
	}

	customLanguageModel struct {
		*defaultLanguageModel
	}
)

// NewLanguageModel returns a model for the database table.
func NewLanguageModel(conn sqlx.SqlConn) LanguageModel {
	return &customLanguageModel{
		defaultLanguageModel: newLanguageModel(conn),
	}
}

func (m *customLanguageModel) withSession(session sqlx.Session) LanguageModel {
	return NewLanguageModel(sqlx.NewSqlConnFromSession(session))
}

// FindByLangIndexes 依據多個 LangIndex 一次批次查詢翻譯資料
func (m *customLanguageModel) FindByLangIndexes(ctx context.Context, langIndexes []string) ([]*Language, error) {
	if len(langIndexes) == 0 {
		return []*Language{}, nil
	}

	placeholders := make([]string, len(langIndexes))

	args := make([]interface{}, len(langIndexes))
	for i, lang := range langIndexes {
		placeholders[i] = "?"
		args[i] = lang
	}

	query := fmt.Sprintf(`
		SELECT %s
		FROM %s
		WHERE LangIndex IN (%s)
	`, languageRowsWithoutGroupAndTime, m.table, strings.Join(placeholders, ","))

	var resp []*Language

	err := m.conn.QueryRowsPartialCtx(ctx, &resp, query, args...)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

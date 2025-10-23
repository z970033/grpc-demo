package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ LanguageModel = (*customLanguageModel)(nil)

type (
	// LanguageModel is an interface to be customized, add more methods here,
	// and implement the added methods in customLanguageModel.
	LanguageModel interface {
		languageModel
		withSession(session sqlx.Session) LanguageModel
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

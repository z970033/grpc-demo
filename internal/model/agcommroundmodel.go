package model

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ AgCommRoundModel = (*customAgCommRoundModel)(nil)

type (
	// AgCommRoundModel is an interface to be customized, add more methods here,
	// and implement the added methods in customAgCommRoundModel.
	AgCommRoundModel interface {
		agCommRoundModel
		withSession(session sqlx.Session) AgCommRoundModel
	}

	customAgCommRoundModel struct {
		*defaultAgCommRoundModel
	}
)

// NewAgCommRoundModel returns a model for the database table.
func NewAgCommRoundModel(conn sqlx.SqlConn) AgCommRoundModel {
	return &customAgCommRoundModel{
		defaultAgCommRoundModel: newAgCommRoundModel(conn),
	}
}

func (m *customAgCommRoundModel) withSession(session sqlx.Session) AgCommRoundModel {
	return NewAgCommRoundModel(sqlx.NewSqlConnFromSession(session))
}

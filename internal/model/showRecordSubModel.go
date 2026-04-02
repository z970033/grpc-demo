package model

import (
	"context"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ ShowRecordSubModel = (*customShowRecordSubModel)(nil)

type (
	// ShowRecordSubModel is an interface to be customized, add more methods here,
	// and implement the added methods in customShowRecordSubModel.
	ShowRecordSubModel interface {
		showRecordSubModel
		withSession(session sqlx.Session) ShowRecordSubModel

		FindByMainIDs(ctx context.Context, mainIDs []uint64) ([]*ShowRecordSub, error)
	}

	customShowRecordSubModel struct {
		*defaultShowRecordSubModel
	}
)

// NewShowRecordSubModel returns a model for the database table.
func NewShowRecordSubModel(conn sqlx.SqlConn) ShowRecordSubModel {
	return &customShowRecordSubModel{
		defaultShowRecordSubModel: newShowRecordSubModel(conn),
	}
}

func (m *customShowRecordSubModel) withSession(session sqlx.Session) ShowRecordSubModel {
	return NewShowRecordSubModel(sqlx.NewSqlConnFromSession(session))
}

func (m *customShowRecordSubModel) FindByMainIDs(
	ctx context.Context,
	mainIDs []uint64,
) ([]*ShowRecordSub, error) {
	if len(mainIDs) == 0 {
		return []*ShowRecordSub{}, nil
	}

	placeholders := make([]string, len(mainIDs))
	args := make([]any, len(mainIDs))

	for i, id := range mainIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(
		"SELECT %s FROM %s WHERE main_id IN (%s) ORDER BY `show_record_sub`.`id` ASC",
		showRecordSubRows,
		m.table,
		strings.Join(placeholders, ","),
	)

	var resp []ShowRecordSub
	if err := m.conn.QueryRowsCtx(ctx, &resp, query, args...); err != nil {
		return nil, err
	}

	result := make([]*ShowRecordSub, len(resp))
	for i := range resp {
		result[i] = &resp[i]
	}

	return result, nil
}

package model

import (
	"context"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ Message2ManagementRecordSubModel = (*customMessage2ManagementRecordSubModel)(nil)

type (
	// Message2ManagementRecordSubModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMessage2ManagementRecordSubModel.
	Message2ManagementRecordSubModel interface {
		message2ManagementRecordSubModel
		withSession(session sqlx.Session) Message2ManagementRecordSubModel
		FindByMainIDs(ctx context.Context, mainIDs []uint64) ([]*Message2ManagementRecordSub, error)
	}

	customMessage2ManagementRecordSubModel struct {
		*defaultMessage2ManagementRecordSubModel
	}
)

// NewMessage2ManagementRecordSubModel returns a model for the database table.
func NewMessage2ManagementRecordSubModel(conn sqlx.SqlConn) Message2ManagementRecordSubModel {
	return &customMessage2ManagementRecordSubModel{
		defaultMessage2ManagementRecordSubModel: newMessage2ManagementRecordSubModel(conn),
	}
}

func (m *customMessage2ManagementRecordSubModel) withSession(session sqlx.Session) Message2ManagementRecordSubModel {
	return NewMessage2ManagementRecordSubModel(sqlx.NewSqlConnFromSession(session))
}

func (m *customMessage2ManagementRecordSubModel) FindByMainIDs(
	ctx context.Context,
	mainIDs []uint64,
) ([]*Message2ManagementRecordSub, error) {
	if len(mainIDs) == 0 {
		return []*Message2ManagementRecordSub{}, nil
	}

	placeholders := make([]string, len(mainIDs))
	args := make([]any, len(mainIDs))

	for i, id := range mainIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(
		"SELECT %s FROM %s WHERE main_id IN (%s) ORDER BY `message2_management_record_sub`.`id` ASC",
		message2ManagementRecordSubRows,
		m.table,
		strings.Join(placeholders, ","),
	)

	var resp []Message2ManagementRecordSub
	if err := m.conn.QueryRowsCtx(ctx, &resp, query, args...); err != nil {
		return nil, err
	}

	result := make([]*Message2ManagementRecordSub, len(resp))
	for i := range resp {
		result[i] = &resp[i]
	}

	return result, nil
}

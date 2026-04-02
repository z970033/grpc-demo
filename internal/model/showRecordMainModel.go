package model

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ ShowRecordMainModel = (*customShowRecordMainModel)(nil)

type (
	// ShowRecordMainModel is an interface to be customized, add more methods here,
	// and implement the added methods in customShowRecordMainModel.
	ShowRecordMainModel interface {
		showRecordMainModel
		withSession(session sqlx.Session) ShowRecordMainModel

		FindMainRecords(
			ctx context.Context,
			in *FindShowRecordMainRequest,
		) ([]*ShowRecordMain, error)

		CountMainRecords(
			ctx context.Context,
			in *CountShowRecordMainRequest,
		) (int64, error)

		InsertRecordMain(
			ctx context.Context,
			in *CountShowRecordMainRequest,
		) (sql.Result, error)
	}

	customShowRecordMainModel struct {
		*defaultShowRecordMainModel
	}
)

// NewShowRecordMainModel returns a model for the database table.
func NewShowRecordMainModel(conn sqlx.SqlConn) ShowRecordMainModel {
	return &customShowRecordMainModel{
		defaultShowRecordMainModel: newShowRecordMainModel(conn),
	}
}

func (m *customShowRecordMainModel) withSession(session sqlx.Session) ShowRecordMainModel {
	return NewShowRecordMainModel(sqlx.NewSqlConnFromSession(session))
}

const (
	queryAndItem          = " AND item = ?"
	queryAndHallID        = " AND hall_id = ?"
	queryAndFunc          = " AND func = ?"
	queryAndOperator      = " AND operator = ?"
	queryAndOperatorID    = " AND operator_id = ?"
	queryAndOperatorIP    = " AND operator_ip = ?"
	queryAndOperatorTier  = " AND operator_tier = ?"
	queryAndOperatorLevel = " AND operator_level = ?"
	queryAndTargetIDJson  = " AND target_id = ?"
)

// CountShowRecordMainRequest 操作記錄主表搜尋條件
type CountShowRecordMainRequest struct {
	HallID        uint64 // 廳主ID
	Func          uint64 // 功能頁籤
	Item          string // 操作項目
	Content       string // 操作內容
	Operator      string // 操作者
	OperatorID    string // 操作者ID
	OperatorIP    string // 操作者IP
	OperatorTier  uint64 // 操作者層級(0:控端, 1:廳主, 2:大股東, 3:股東, 4:總代理, 5:代理, 6:會員)
	OperatorLevel string // 操作者等級(D:系統, C:控端, Ｈ:廳主端, S:廳主子帳號)
	StartDate     string // 開始時間
	EndDate       string // 結束時間
	TargetID      uint64 // 目標ID
}

func (m *customShowRecordMainModel) InsertRecordMain(
	ctx context.Context,
	data *CountShowRecordMainRequest,
) (sql.Result, error) {
	const insertColumns = "`hall_id`,`func`,`item`,`target_id`,`content`,`operator`,`operator_id`,`operator_ip`,`operator_tier`,`operator_level`"

	query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", m.table, insertColumns)
	ret, err := m.conn.ExecCtx(ctx, query, data.HallID, data.Func, data.Item, data.TargetID, data.Content, data.Operator, data.OperatorID, data.OperatorIP, data.OperatorTier, data.OperatorLevel)

	return ret, err
}

func (m *customShowRecordMainModel) CountMainRecords(
	ctx context.Context,
	in *CountShowRecordMainRequest,
) (int64, error) {
	query := `
		SELECT COUNT(1)
		FROM show_record_main
		WHERE created_at BETWEEN ? AND ?
	`
	args := []any{
		in.StartDate + " 00:00:00",
		in.EndDate + " 23:59:59",
	}

	if in.Item != "" {
		query += queryAndItem

		args = append(args, in.Item)
	}

	if in.HallID != 0 {
		query += queryAndHallID

		args = append(args, in.HallID)
	}

	if in.Func != 0 {
		query += queryAndFunc

		args = append(args, in.Func)
	}

	if in.Operator != "" {
		query += queryAndOperator

		args = append(args, in.Operator)
	}

	if in.OperatorID != "" && in.OperatorID != "0" {
		query += queryAndOperatorID

		args = append(args, in.OperatorID)
	}

	if in.OperatorIP != "" {
		if strings.Contains(in.OperatorIP, ":") {
			query += " AND `operator_ip_bin` >= INET6_ATON(?) AND `operator_ip_bin` <= INET6_ATON(?)"

			args = append(args, in.OperatorIP+"::", in.OperatorIP+":ffff:ffff:ffff:ffff")
		} else {
			query += " AND `operator_ip_bin` = INET6_ATON(?)"

			args = append(args, in.OperatorIP)
		}
	}

	if in.OperatorTier != 0 {
		query += queryAndOperatorTier

		args = append(args, in.OperatorTier)
	}

	if in.OperatorLevel != "" {
		query += queryAndOperatorLevel

		args = append(args, in.OperatorLevel)
	}

	if in.TargetID != 0 {
		query += queryAndTargetIDJson

		args = append(args, in.TargetID)
	}

	var count int64
	if err := m.conn.QueryRowCtx(ctx, &count, query, args...); err != nil {
		return 0, err
	}

	return count, nil
}

// FindShowRecordMainRequest 操作記錄主表搜尋條件
type FindShowRecordMainRequest struct {
	HallID        uint64 // 廳主ID
	Func          uint64 // 功能頁籤
	Item          string // 操作項目
	Content       string // 操作內容
	Operator      string // 操作者
	OperatorID    string // 操作者ID
	OperatorIP    string // 操作者IP
	OperatorTier  uint64 // 操作者層級(0:控端, 1:廳主, 2:大股東, 3:股東, 4:總代理, 5:代理, 6:會員)
	OperatorLevel string // 操作者等級(D:系統, C:控端, Ｈ:廳主端, S:廳主子帳號)
	StartDate     string // 開始時間
	EndDate       string // 結束時間
	TargetID      uint64 // 目標ID
	Limit         uint64 // 限制
	Offset        uint64 // 偏移
}

func (m *customShowRecordMainModel) FindMainRecords(
	ctx context.Context,
	in *FindShowRecordMainRequest,
) ([]*ShowRecordMain, error) {
	query := `
		SELECT *
		FROM show_record_main
		WHERE created_at BETWEEN ? AND ?
	`
	args := []any{in.StartDate + " 00:00:00", in.EndDate + " 23:59:59"}

	if in.Item != "" {
		query += queryAndItem

		args = append(args, in.Item)
	}

	// 動態條件
	if in.HallID != 0 {
		query += queryAndHallID

		args = append(args, in.HallID)
	}

	if in.Func != 0 {
		query += queryAndFunc

		args = append(args, in.Func)
	}

	if in.Operator != "" {
		query += queryAndOperator

		args = append(args, in.Operator)
	}

	if in.OperatorID != "" && in.OperatorID != "0" {
		query += queryAndOperatorID

		args = append(args, in.OperatorID)
	}

	// 搜尋操作者IP
	if in.OperatorIP != "" {
		if strings.Contains(in.OperatorIP, ":") {
			// ipv6
			query += " AND `operator_ip_bin` >= INET6_ATON(?) AND `operator_ip_bin` <= INET6_ATON(?)"

			args = append(args, in.OperatorIP+"::", in.OperatorIP+":ffff:ffff:ffff:ffff")
		} else {
			// ipv4
			query += " AND `operator_ip_bin` = INET6_ATON(?)"

			args = append(args, in.OperatorIP)
		}
	}

	if in.OperatorTier != 0 {
		query += queryAndOperatorTier

		args = append(args, in.OperatorTier)
	}

	if in.OperatorLevel != "" {
		query += queryAndOperatorLevel

		args = append(args, in.OperatorLevel)
	}

	if in.TargetID != 0 {
		query += queryAndTargetIDJson

		args = append(args, in.TargetID)
	}

	// 排序 + 分頁
	query += " ORDER BY created_at DESC"

	if in.Limit != 0 {
		query += " LIMIT ?"

		args = append(args, in.Limit)
	}

	if in.Offset != 0 {
		query += " OFFSET ?"

		args = append(args, in.Offset)
	}

	var resp []ShowRecordMain
	if err := m.conn.QueryRowsCtx(ctx, &resp, query, args...); err != nil {
		return nil, err
	}

	result := make([]*ShowRecordMain, len(resp))
	for i := range resp {
		result[i] = &resp[i]
	}

	return result, nil
}

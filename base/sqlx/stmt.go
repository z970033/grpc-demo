package sqlx

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// BaseStmtSession 包裝原本的 StmtSession，加上 DB log
type BaseStmtSession struct {
	sqlx.StmtSession
	query string
	ctx   context.Context
	conn  *BaseMysqlSqlxConn
}

// Exec 執行 SQL，並回傳 sql.Result
func (s *BaseStmtSession) Exec(args ...any) (sql.Result, error) {
	res, err := s.conn.withDBLog(s.ctx, s.query, args, func() (any, error) {
		return s.StmtSession.Exec(args...)
	})
	if res == nil {
		return nil, err
	}

	resTyped, ok := res.(sql.Result)
	if !ok {
		return nil, fmt.Errorf("unexpected result type: %T", res)
	}

	return resTyped, err
}

// ExecCtx 與 Exec 類似，但可自訂 context
func (s *BaseStmtSession) ExecCtx(ctx context.Context, args ...any) (sql.Result, error) {
	res, err := s.conn.withDBLog(ctx, s.query, args, func() (any, error) {
		return s.StmtSession.ExecCtx(ctx, args...)
	})
	if res == nil {
		return nil, err
	}

	resTyped, ok := res.(sql.Result)
	if !ok {
		return nil, fmt.Errorf("unexpected result type: %T", res)
	}

	return resTyped, err
}

// QueryRow 執行查詢，並將結果填充到 v 中 (單列查詢)
func (s *BaseStmtSession) QueryRow(v any, args ...any) error {
	_, err := s.conn.withDBLog(s.ctx, s.query, args, func() (any, error) {
		return nil, s.StmtSession.QueryRow(v, args...)
	})

	return err
}

// QueryRowCtx 與 QueryRow 類似，但可自訂 context
func (s *BaseStmtSession) QueryRowCtx(ctx context.Context, v any, args ...any) error {
	_, err := s.conn.withDBLog(ctx, s.query, args, func() (any, error) {
		return nil, s.StmtSession.QueryRowCtx(ctx, v, args...)
	})

	return err
}

// QueryRowPartial 執行部分欄位查詢，單列
func (s *BaseStmtSession) QueryRowPartial(v any, args ...any) error {
	_, err := s.conn.withDBLog(s.ctx, s.query, args, func() (any, error) {
		return nil, s.StmtSession.QueryRowPartial(v, args...)
	})

	return err
}

// QueryRowPartialCtx 與 QueryRowPartial 類似，但可自訂 context
func (s *BaseStmtSession) QueryRowPartialCtx(ctx context.Context, v any, args ...any) error {
	_, err := s.conn.withDBLog(ctx, s.query, args, func() (any, error) {
		return nil, s.StmtSession.QueryRowPartialCtx(ctx, v, args...)
	})

	return err
}

// QueryRows 執行多列查詢，將結果填充到 v 中 (完整欄位)
func (s *BaseStmtSession) QueryRows(v any, args ...any) error {
	_, err := s.conn.withDBLog(s.ctx, s.query, args, func() (any, error) {
		return nil, s.StmtSession.QueryRows(v, args...)
	})

	return err
}

// QueryRowsCtx 與 QueryRows 類似，但可自訂 context
func (s *BaseStmtSession) QueryRowsCtx(ctx context.Context, v any, args ...any) error {
	_, err := s.conn.withDBLog(ctx, s.query, args, func() (any, error) {
		return nil, s.StmtSession.QueryRowsCtx(ctx, v, args...)
	})

	return err
}

// QueryRowsPartial 執行多列查詢，只選取部分欄位
func (s *BaseStmtSession) QueryRowsPartial(v any, args ...any) error {
	_, err := s.conn.withDBLog(s.ctx, s.query, args, func() (any, error) {
		return nil, s.StmtSession.QueryRowsPartial(v, args...)
	})

	return err
}

// QueryRowsPartialCtx 與 QueryRowsPartial 類似，但可自訂 context
func (s *BaseStmtSession) QueryRowsPartialCtx(ctx context.Context, v any, args ...any) error {
	_, err := s.conn.withDBLog(ctx, s.query, args, func() (any, error) {
		return nil, s.StmtSession.QueryRowsPartialCtx(ctx, v, args...)
	})

	return err
}

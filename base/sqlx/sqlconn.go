package sqlx

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"grpc-demo/base/log"
	"reflect"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/core/timex"
)

type (
	// 專門用來回傳 row 數
	rowCount int64
	dbRole   string

	// BaseDBConf DB 相關設定
	BaseDBConf struct {
		DNS string
		//nolint:staticcheck // optional、default 是 go-zero 框架使用
		SlowLogThreshold time.Duration `json:",default=1s"` // 慢請求閾值，超過此時間記錄 slow log
	}

	// BaseMysqlSqlxConn 包含 嵌入 go-zero 原生sqlx.SqlConn 與 自定義 Master/Slave 切換管理
	BaseMysqlSqlxConn struct {
		sqlx.SqlConn
		slave            sqlx.SqlConn // Slave 連線
		masterInfo       dbInfo       // Master 資料庫 資訊
		slaveInfo        dbInfo       // Slave 資料庫 資訊
		onlySlave        bool         // 是否只使用 Slave
		source           dbRole       // "master" / "slave"，紀錄目前用哪個
		enableAutoSwitch bool         // 是否啟用自動切換 master/slave(預設開啟)
		forceMasterOnce  atomic.Bool  // 這次操作是否強制使用 Master
		// key              string       // 取DB資訊的key
	}

	// DSN 資訊
	dsnInfo struct {
		Masked string // 例如: 127.0.0.1:3306/db_name
		Full   string // 完整DSN: user:pass@tcp(127.0.0.1:3306)/db_name?charset=utf8mb4
	}

	dbInfo struct {
		dsn              dsnInfo
		slowLogThreshold time.Duration
	}
)

const (
	roleMaster dbRole = "master"
	roleSlave  dbRole = "slave"
)

// NewBaseMysqlConn 建立一個僅有 Master 的 BaseMysqlSqlxConn
func NewBaseMysqlConn(dbCfg BaseDBConf) *BaseMysqlSqlxConn {
	// 先檢查 DSN 是否正確
	cfg, err := mysql.ParseDSN(dbCfg.DNS)
	logx.Must(err)

	conn := sqlx.NewMysql(dbCfg.DNS)

	return &BaseMysqlSqlxConn{
		SqlConn: conn,
		masterInfo: dbInfo{
			dsn: dsnInfo{
				Masked: cfg.Addr + "/" + cfg.DBName,
				Full:   dbCfg.DNS,
			},
			slowLogThreshold: dbCfg.SlowLogThreshold,
		},
		onlySlave:        false,
		source:           roleMaster,
		enableAutoSwitch: false, // 預設沒有 slave，所以先關閉
	}
}

// NewBaseMysqlSlaveConn 建立一個僅有 Slave 的 BaseMysqlSqlxConn
func NewBaseMysqlSlaveConn(dbCfg BaseDBConf) *BaseMysqlSqlxConn {
	// 先檢查 DSN 是否正確
	cfg, err := mysql.ParseDSN(dbCfg.DNS)
	logx.Must(err)

	conn := sqlx.NewMysql(dbCfg.DNS)

	return &BaseMysqlSqlxConn{
		SqlConn: conn,
		slave:   conn,
		slaveInfo: dbInfo{
			dsn: dsnInfo{
				Masked: cfg.Addr + "/" + cfg.DBName,
				Full:   dbCfg.DNS,
			},
			slowLogThreshold: dbCfg.SlowLogThreshold,
		},
		onlySlave:        true,
		source:           roleSlave,
		enableAutoSwitch: true,
	}
}

// WithSlave 為已建立的 Master 的 BaseMysqlSqlxConn 加入 Slave 連線
func (conn *BaseMysqlSqlxConn) WithSlave(dbCfg BaseDBConf) *BaseMysqlSqlxConn {
	if conn.onlySlave {
		panic("不可呼叫此func")
	}

	cfg, err := mysql.ParseDSN(dbCfg.DNS)
	logx.Must(err)

	connSlave := sqlx.NewMysql(dbCfg.DNS)

	conn.slave = connSlave
	conn.slaveInfo = dbInfo{
		dsn: dsnInfo{
			Masked: cfg.Addr + "/" + cfg.DBName,
			Full:   dbCfg.DNS,
		},
		slowLogThreshold: dbCfg.SlowLogThreshold,
	}

	conn.enableAutoSwitch = true // 有 slave，才啟用 auto switch

	return conn
}

func (conn *BaseMysqlSqlxConn) withDBLog(
	ctx context.Context,
	query string,
	args []any,
	fn func() (any, error),
) (any, error) {
	startTime := timex.Now()
	res, err := fn()
	duration := timex.Since(startTime)

	// callerInfo 提前，slow log 和 flow log 都需要
	caller, funcName := callerInfo()

	dbInfo := conn.masterInfo
	if conn.source == roleSlave {
		dbInfo = conn.slaveInfo
	}

	fullDsn := fmt.Sprintf("%s(%s)", dbInfo.dsn.Masked, conn.source)

	encryptedArgs, encryptErr := log.EncryptData(fmt.Sprintf("%v", args), []byte(log.EncryptKey))
	if encryptErr != nil {
		logc.Error(ctx, "DB 參數加密失敗：", encryptErr)
	}

	// 整理sql、參數
	sqlStr := fmt.Sprintf("SQL: %s, args: %v", query, encryptedArgs)

	defaultThreshold := dbInfo.slowLogThreshold

	threshold := log.GetSlowLogThreshold(ctx, funcName, defaultThreshold)
	if threshold > 0 && duration >= threshold {
		slowEntry := log.DBSlowLogEntry{
			BaseSlowLogEntry: log.BaseSlowLogEntry{
				Type:    "DB",
				Content: fmt.Sprintf("耗時: %.3fs (閾值: %.3fs)", duration.Seconds(), threshold.Seconds()),
			},
			SQL: sqlStr,
			DNS: fullDsn,
		}

		log.AddSlowLog(ctx, slowEntry)
	}

	// 未開啟自動流線記錄，直接執行查詢不記錄
	if !log.IsAutoTrace(ctx) {
		return res, err
	}

	entry := &log.DBEntry{
		BaseLogEntry: log.BaseLogEntry{
			Type:        "SQL",
			Content:     sqlStr,
			Timestamp:   time.Now(),
			DurationSec: duration.Seconds(),
		},
		Caller: caller,
		Dsn:    fullDsn,
	}

	// 計算執行成功的數量
	if res != nil {
		switch v := res.(type) {
		case sql.Result: // Exec
			if rows, e := v.RowsAffected(); e == nil {
				entry.Rows = rows
			}
		case []map[string]any: // Query 多筆
			entry.Rows = int64(len(v))
		case map[string]any: // QueryRow 單筆
			entry.Rows = 1
		case rowCount: // 自訂型別，避免假資料
			entry.Rows = int64(v)
		default:
			// 其他型別就不處理
		}
	}

	// 有錯誤、不是查不到資料
	if err != nil && !errors.Is(err, sqlx.ErrNotFound) {
		logc.Errorf(ctx, "sql error: %v, %s", err, sqlStr)
	}

	// 寫入log蒐集器
	log.AddLog(ctx, entry)

	return res, err
}

func callerInfo() (string, string) {
	// skip=3 抓到真正的呼叫者
	pc, file, line, ok := runtime.Caller(3)
	if !ok {
		return "unknown:0", ""
	}

	funcName := runtime.FuncForPC(pc).Name()

	return fmt.Sprintf("%s:%d", file, line), funcName
}

// QueryRow (無 context)
func (conn *BaseMysqlSqlxConn) QueryRow(v any, query string, args ...any) error {
	_, err := conn.withDBLog(context.Background(), query, args, func() (any, error) {
		e := conn.autoSwitch(query).QueryRow(v, query, args...)
		if e != nil {
			return nil, e
		}

		return rowCount(1), nil
	})

	return err
}

// QueryRowCtx 執行單筆查詢，支援 context
func (conn *BaseMysqlSqlxConn) QueryRowCtx(ctx context.Context, v any, query string, args ...any) error {
	_, err := conn.withDBLog(ctx, query, args, func() (any, error) {
		e := conn.autoSwitch(query).QueryRowCtx(ctx, v, query, args...)
		if e != nil {
			return nil, e
		}

		return rowCount(1), nil
	})

	return err
}

// QueryRowPartial 執行單筆查詢，允許部分欄位，不使用 context
func (conn *BaseMysqlSqlxConn) QueryRowPartial(v any, query string, args ...any) error {
	_, err := conn.withDBLog(context.Background(), query, args, func() (any, error) {
		e := conn.autoSwitch(query).QueryRowPartial(v, query, args...)
		if e != nil {
			return nil, e
		}

		return rowCount(1), nil
	})

	return err
}

// QueryRowPartialCtx 執行單筆查詢，允許部分欄位，使用 context
func (conn *BaseMysqlSqlxConn) QueryRowPartialCtx(ctx context.Context, v any, query string, args ...any) error {
	_, err := conn.withDBLog(ctx, query, args, func() (any, error) {
		e := conn.autoSwitch(query).QueryRowPartialCtx(ctx, v, query, args...)
		if e != nil {
			return nil, e
		}

		return rowCount(1), nil
	})

	return err
}

// Exec 執行單筆或多筆 SQL 指令，不使用 context
func (conn *BaseMysqlSqlxConn) Exec(query string, args ...any) (sql.Result, error) {
	res, err := conn.withDBLog(context.Background(), query, args, func() (any, error) {
		return conn.autoSwitch(query).Exec(query, args...)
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

// ExecCtx 執行單筆或多筆 SQL 指令，支援 context
func (conn *BaseMysqlSqlxConn) ExecCtx(ctx context.Context, query string, args ...any) (sql.Result, error) {
	res, err := conn.withDBLog(ctx, query, args, func() (any, error) {
		return conn.autoSwitch(query).ExecCtx(ctx, query, args...)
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

// QueryRows 執行多筆查詢，不使用 context
func (conn *BaseMysqlSqlxConn) QueryRows(v any, query string, args ...any) error {
	_, err := conn.withDBLog(context.Background(), query, args, func() (any, error) {
		e := conn.autoSwitch(query).QueryRows(v, query, args...)
		if e != nil {
			return nil, e
		}

		return rowCount(getSliceLen(v)), nil
	})

	return err
}

// QueryRowsCtx 執行多筆查詢，使用 context
func (conn *BaseMysqlSqlxConn) QueryRowsCtx(ctx context.Context, v any, query string, args ...any) error {
	_, err := conn.withDBLog(ctx, query, args, func() (any, error) {
		e := conn.autoSwitch(query).QueryRowsCtx(ctx, v, query, args...)
		if e != nil {
			return nil, e
		}

		return rowCount(getSliceLen(v)), nil
	})

	return err
}

// QueryRowsPartial 執行多筆查詢，允許部分欄位，不使用 context
func (conn *BaseMysqlSqlxConn) QueryRowsPartial(v any, query string, args ...any) error {
	_, err := conn.withDBLog(context.Background(), query, args, func() (any, error) {
		e := conn.autoSwitch(query).QueryRowsPartial(v, query, args...)
		if e != nil {
			return nil, e
		}

		return rowCount(getSliceLen(v)), nil
	})

	return err
}

// QueryRowsPartialCtx 執行多筆查詢，允許部分欄位，使用 context
func (conn *BaseMysqlSqlxConn) QueryRowsPartialCtx(ctx context.Context, v any, query string, args ...any) error {
	_, err := conn.withDBLog(ctx, query, args, func() (any, error) {
		e := conn.autoSwitch(query).QueryRowsPartialCtx(ctx, v, query, args...)
		if e != nil {
			return nil, e
		}

		return rowCount(getSliceLen(v)), nil
	})

	return err
}

// TransactCtx 執行一個 transaction，callback 內的操作會自動 commit 或 rollback
func (conn *BaseMysqlSqlxConn) TransactCtx(
	ctx context.Context,
	fn func(ctx context.Context, session sqlx.Session) error,
) error {
	// 先記錄開始 log
	if _, startErr := conn.withDBLog(ctx, "TRANSACTION START", nil, func() (any, error) {
		return nil, nil
	}); startErr != nil {
		return startErr
	}

	// 真正執行 transaction，同時記 log
	_, err := conn.withDBLog(ctx, "TRANSACTION END", nil, func() (any, error) {
		return nil, conn.autoSwitch("").TransactCtx(ctx, fn)
	})

	return err
}

// 共用工具：取得 slice 長度
func getSliceLen(v any) int {
	rv := reflect.ValueOf(v)
	if !rv.IsValid() {
		return 0
	}

	if rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return 0
		}

		rv = rv.Elem()
	}

	if rv.Kind() == reflect.Slice {
		return rv.Len()
	}

	return 0
}

// autoSwitch 根據 SQL 語句自動決定使用 Master 或 Slave 連線
func (conn *BaseMysqlSqlxConn) autoSwitch(query string) sqlx.SqlConn {
	// 預設走 Master
	conn.source = roleMaster

	switch {
	// 如果標記了一次性強制走 Master，優先使用 Master
	case conn.forceMasterOnce.Swap(false): // 讀取並自動清空

	// 自動切換邏輯
	case conn.enableAutoSwitch:
		trimmed := strings.TrimSpace(strings.ToLower(query))
		if strings.HasPrefix(trimmed, "select") && conn.slave != nil {
			conn.source = roleSlave
		}

		if conn.onlySlave && conn.source != roleSlave {
			panic(fmt.Sprintf(
				"非法語法: %s，isSlave: %t，DSN: %s",
				query,
				conn.onlySlave,
				conn.slaveInfo.dsn.Masked,
			))
		}
	}

	return conn.checkConn()
}

// UseMasterOnce 對當前操作標記一次性強制使用 Master
func (conn *BaseMysqlSqlxConn) UseMasterOnce() {
	if conn.onlySlave {
		panic("尚未設置master，不能使用此func")
	}

	// conn.forceMasterOnce = true
	conn.forceMasterOnce.Store(true)
}

// UseMasterOnce 是對外輔助函數，接受 sqlx.SqlConn 接口，若支援 UseMasterOnce 則呼叫
func UseMasterOnce(conn sqlx.SqlConn) {
	// 透過 type assertion 檢查是否有 UseMasterOnce 方法
	if c, ok := conn.(interface{ UseMasterOnce() }); ok {
		c.UseMasterOnce()
	}
}

// SetAutoSwitch 設置是否啟用自動切換 Master/Slave
func (conn *BaseMysqlSqlxConn) SetAutoSwitch(enabled bool) {
	if enabled && conn.slave == nil {
		panic("尚未設置slave，無法開啟自動切換")
	}

	if !enabled && conn.onlySlave {
		panic("尚未設置master，無法關閉自動切換")
	}

	conn.enableAutoSwitch = enabled
}

// SetAutoSwitch 是對外輔助函數，接受 sqlx.SqlConn 接口，若支援 SetAutoSwitch 則呼叫
func SetAutoSwitch(conn sqlx.SqlConn, enabled bool) {
	if c, ok := conn.(interface{ SetAutoSwitch(bool) }); ok {
		c.SetAutoSwitch(enabled)
	}
}

func (conn *BaseMysqlSqlxConn) checkConn() sqlx.SqlConn {
	if conn.source == roleMaster {
		return conn.SqlConn
	}

	return conn.slave
}

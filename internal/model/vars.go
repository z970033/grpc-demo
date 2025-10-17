package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

// ErrNotFound 表示資料庫查詢時找不到任何紀錄的錯誤
var ErrNotFound = sqlx.ErrNotFound

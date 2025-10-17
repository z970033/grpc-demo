package config

import "github.com/zeromicro/go-zero/zrpc"

// Config 定義 RPC 服務的設定結構
type Config struct {
	zrpc.RpcServerConf // go-zero 的 RPC 伺服器設定

	// DB 的相關設定
	DataBase struct {
		CommissionM string
		CommissionS string
	}
}

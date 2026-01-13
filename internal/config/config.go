package config

import (
	"grpc-demo/base/api"
	"grpc-demo/base/redis"

	"github.com/zeromicro/go-zero/zrpc"
)

// DemoConfig 定義 Demo RPC 服務的設定結構
type DemoConfig struct {
	// go-zero 的 RPC 伺服器設定
	zrpc.RpcServerConf

	// DB 的相關設定
	DataBase struct {
		CommissionM string
		CommissionS string
		BbCommonM   string
		BbCommonS   string
	}

	// redis 的相關設定
	RedisCfg struct {
		FeedbackM redis.BaseRedisConf
		TelegramM redis.BaseRedisConf
		LocalM    redis.BaseRedisConf
	}

	// api 的相關設定
	API struct {
		Acc api.BaseAPIConf
	}
}

// PopupNoticeConfig 定義 PopupNotice RPC 服務的設定結構
type PopupNoticeConfig struct {
	// go-zero 的 RPC 伺服器設定
	zrpc.RpcServerConf
}

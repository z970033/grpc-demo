package cache

import "time"

type (
	// Option 定義了每次快取操作的詳細設定
	Option struct {
		Key        string
		TTL        time.Duration // 零值 = 用預設
		ForceWrite bool          // 強制寫入，忽略記憶體閾值限制
	}

	// MixOption 專用於混合快取模式 (Memory + Redis)
	MixOption struct {
		Option
		CheckKey  string        // 要檢查的key
		RedisName string        // 指定要與哪一個 Redis 實體混合使用
		RedisTTL  time.Duration // Redis TTL
	}
)

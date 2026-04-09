package cache

import "time"

type (
	// Option 定義了每次快取操作的詳細設定
	Option struct {
		Key string
		TTL time.Duration // 零值 = 用預設
	}
)

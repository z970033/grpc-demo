package monitor

// Monitor 記憶體監控介面
type Monitor interface {
	// IsEnabled 回傳是否啟用記憶體監控
	// 非 Linux 或不在 cgroup 環境下會回傳 false
	IsEnabled() bool

	// GetUsage 回傳當前記憶體使用率，範圍 0~1
	// 例如：0.5 表示使用了 50%
	// 未啟用或無法取得時回傳 0
	GetUsage() (float64, error)
}

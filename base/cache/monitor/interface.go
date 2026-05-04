package monitor

// Monitor 記憶體監控介面
type Monitor interface {
	IsEnabled() bool
	IsOverThreshold() (bool, error)
}

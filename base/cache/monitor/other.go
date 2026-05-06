//go:build !linux

package monitor

// noopMonitor 非 Linux 平台的空實作
// 在 macOS 或 Windows 等開發環境下，記憶體監控不啟用
type noopMonitor struct{}

var _ Monitor = (*noopMonitor)(nil)

// NewMonitor 建立 Monitor
// 非 Linux 平台下為空實作，不進行任何監控
func NewMonitor() Monitor {
	return &noopMonitor{}
}

// IsEnabled 非 Linux 平台永遠回傳 false
func (m *noopMonitor) IsEnabled() bool {
	return false
}

// GetUsage 非 Linux 平台永遠回傳 0
// 不影響快取正常寫入
func (m *noopMonitor) GetUsage() (float64, error) {
	return 0, nil
}

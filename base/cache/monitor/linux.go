//go:build linux

package monitor

import (
	"fmt"
	"os"

	"github.com/containerd/cgroups/v3"
	"github.com/containerd/cgroups/v3/cgroup1"
	"github.com/containerd/cgroups/v3/cgroup2"
)

// memoryThreshold 記憶體使用率閾值，超過此值則拒絕寫入快取
const memoryThreshold = 0.5

// linuxMonitor Linux 平台的 cgroup 記憶體監控實作
// 支援 cgroup v1 和 v2，自動偵測版本
type linuxMonitor struct {
	// mode cgroup 版本模式
	mode cgroups.CGMode

	// enabled 是否啟用監控，不在 cgroup 環境下為 false
	enabled bool
}

var _ Monitor = (*linuxMonitor)(nil)

// NewMonitor 建立 Monitor
// 自動偵測 cgroup 版本，若不在 cgroup 環境下則停用監控
func NewMonitor() Monitor {
	mode := cgroups.Mode()

	// Unified = cgroup v2, Legacy/Hybrid = cgroup v1
	enabled := mode == cgroups.Unified || mode == cgroups.Legacy || mode == cgroups.Hybrid

	return &linuxMonitor{
		mode:    mode,
		enabled: enabled,
	}
}

// IsEnabled 回傳是否啟用記憶體監控
func (m *linuxMonitor) IsEnabled() bool {
	return m.enabled
}

// IsOverThreshold 檢查當前記憶體使用率是否超過閾值
// 未啟用時永遠回傳 false，不影響正常寫入
func (m *linuxMonitor) IsOverThreshold() (bool, error) {
	if !m.enabled {
		return false, nil
	}

	switch m.mode {
	case cgroups.Unified:
		return m.checkV2()
	case cgroups.Legacy, cgroups.Hybrid:
		return m.checkV1()
	default:
		return false, nil
	}
}

// checkV2 透過 cgroup v2 取得記憶體使用率
func (m *linuxMonitor) checkV2() (bool, error) {
	// 取得當前 process 的 cgroup 路徑
	cgroupPath, err := cgroup2.PidGroupPath(os.Getpid())
	if err != nil {
		return false, fmt.Errorf("cgroup v2 取得路徑失敗: %w", err)
	}

	manager, err := cgroup2.Load(cgroupPath)
	if err != nil {
		return false, fmt.Errorf("cgroup v2 載入失敗: %w", err)
	}

	stat, err := manager.Stat()
	if err != nil {
		return false, fmt.Errorf("cgroup v2 取得 stats 失敗: %w", err)
	}

	if stat.Memory == nil {
		return false, nil
	}

	usage := stat.Memory.Usage
	limit := stat.Memory.UsageLimit

	// limit 為 0 或 ^uint64(0) 表示沒有設定上限，無法計算使用率
	if limit == 0 || limit == ^uint64(0) {
		return false, nil
	}

	return float64(usage)/float64(limit) >= memoryThreshold, nil
}

// checkV1 透過 cgroup v1 取得記憶體使用率
func (m *linuxMonitor) checkV1() (bool, error) {
	manager, err := cgroup1.Load(cgroup1.PidPath(os.Getpid()))
	if err != nil {
		return false, fmt.Errorf("cgroup v1 載入失敗: %w", err)
	}

	// IgnoreNotExist 忽略不存在的檔案，例如未啟用 swap 時的 swap 統計
	stat, err := manager.Stat(cgroup1.IgnoreNotExist)
	if err != nil {
		return false, fmt.Errorf("cgroup v1 取得 stats 失敗: %w", err)
	}

	if stat.Memory == nil {
		return false, nil
	}

	usage := stat.Memory.Usage.Usage
	limit := stat.Memory.Usage.Limit

	// limit 為 0 或 ^uint64(0) 表示沒有設定上限，無法計算使用率
	if limit == 0 || limit == ^uint64(0) {
		return false, nil
	}

	return float64(usage)/float64(limit) >= memoryThreshold, nil
}

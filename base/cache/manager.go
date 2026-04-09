package cache

type (
	// Manager 是快取系統的進入點，負責管理各種儲存介質
	Manager struct {
		Memory MemoryCache
	}
)

// NewManager 建立並回傳一個全新的快取管理器實體
func NewManager() *Manager {
	return &Manager{}
}

// WithMemory 用來注入具體的記憶體快取實作
func (m *Manager) WithMemory(mem MemoryCache) *Manager {
	m.Memory = mem

	return m
}

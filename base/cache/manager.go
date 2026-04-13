package cache

import "grpc-demo/base/redis"

type (
	// Manager 是快取系統的進入點，負責管理各種儲存介質
	Manager struct {
		Memory MemoryCache
		redis  map[string]RedisCache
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

// WithRedis 採用合併 (Merge) 策略注入多個 Redis 連線。
func (m *Manager) WithRedis(conns map[string]redis.MSConn) *Manager {
	if conns == nil {
		return m
	}

	// 確保內部的 map 已經初始化
	if m.redis == nil {
		m.redis = make(map[string]RedisCache, len(conns))
	}

	for name, conn := range conns {
		if conn != nil {
			m.redis[name] = NewRedisCache(conn)
		}
	}

	return m
}

// Redis 根據名稱獲取指定的 Redis 快取實例 (RedisCache 介面)。
func (m *Manager) Redis(name string) RedisCache {
	// 呼叫端拿到後建議進行 nil 檢查
	return m.redis[name]
}

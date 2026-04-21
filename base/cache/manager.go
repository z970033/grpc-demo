package cache

import (
	"context"
	"fmt"
	"grpc-demo/base/redis"
	"grpc-demo/pkg/apperr"
	"strings"

	"github.com/zeromicro/go-zero/core/logc"
)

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

// Key 組合快取的key
func (m *Manager) Key(parts ...string) string {
	return strings.Join(parts, ":")
}

// MixTakeCtx 提供一站式的混合快取解決方案。
func (m *Manager) MixTakeCtx(ctx context.Context, opt MixOption, loader func() (string, error)) (string, error) {
	if m.Memory == nil {
		return "", apperr.New("待新增錯誤代碼", "Memory cache is not initialized")
	}

	// 取得指定的 Redis 實例
	rCache := m.Redis(opt.RedisName)
	if rCache == nil {
		return "", apperr.New("待新增錯誤代碼", "Redis instance not found: "+opt.RedisName)
	}

	// 優先檢查本地記憶體 (L1 Memory)
	if val, ok := m.Memory.Get(opt.Option); ok {
		if strVal, ok := val.(string); ok {
			return strVal, nil
		}

		logc.Errorf(ctx, "MixTakeCtx Memory 型別斷言失敗, key: %s, val: %v", opt.Key, val)
	}

	// 回填 L1，使用獨立的 MemoryTTL
	memOpt := opt.Option

	// redis 不設時間
	opt.TTL = 0

	// 本地未命中，檢查 Redis (L2 Redis)
	val, err := rCache.TakeCtx(ctx, opt.Option, loader)
	if err != nil {
		return "", err
	}

	// 回填本地快取 (L1 Memory)
	m.Memory.Set(memOpt, val)

	return val, nil
}

// MixHGetTakeCtx 提供針對 Hash 結構單一欄位的混合快取解決方案
// 流程：L1 (Memory) -> L2 (Redis HGet) -> Loader (資料來源)
func (m *Manager) MixHGetTakeCtx(ctx context.Context, opt MixOption, field string, loader func() (string, error)) (string, error) {
	if m.Memory == nil {
		return "", apperr.New("待新增錯誤代碼", "Memory cache is not initialized")
	}

	rCache := m.Redis(opt.RedisName)
	if rCache == nil {
		return "", apperr.New("待新增錯誤代碼", "Redis instance not found: "+opt.RedisName)
	}

	// 構建 L1 專用的 Option (將 Key 與 Field 組合，避免衝突)
	// 格式範例: "user_hash_key:field_name"
	memOpt := opt.Option
	memOpt.Key = fmt.Sprintf("%s:%s", opt.Key, field)

	// 優先檢查本地記憶體 (L1 Memory)
	if val, ok := m.Memory.Get(memOpt); ok {
		if strVal, ok := val.(string); ok {
			return strVal, nil
		}

		logc.Errorf(ctx, "MixHGetTakeCtx Memory 型別斷言失敗, key: %s, val: %v", memOpt.Key, val)
	}

	// Redis 不設過期時間
	opt.TTL = 0

	// 本地未命中，呼叫 Redis 的 HGetTakeCtx (L2 Redis)
	val, err := rCache.HGetTakeCtx(ctx, opt.Option, field, loader)
	if err != nil {
		return "", err
	}

	// 回填本地快取 (L1 Memory)
	m.Memory.Set(memOpt, val)

	return val, nil
}

// MixHMGetTakeCtx 提供針對 Hash 結構多個欄位的混合快取解決方案。
// 流程：L1 (Memory) 部分命中 -> L2 (Redis HMGet) 補齊缺失 -> Loader (資料來源) 最終備援
func (m *Manager) MixHMGetTakeCtx(ctx context.Context, opt MixOption, fields []string, loader func() (map[string]string, error)) (map[string]string, error) {
	if m.Memory == nil {
		return nil, apperr.New("待新增錯誤代碼", "Memory cache is not initialized")
	}

	rCache := m.Redis(opt.RedisName)
	if rCache == nil {
		return nil, apperr.New("待新增錯誤代碼", "Redis instance not found: "+opt.RedisName)
	}

	memOpt := opt.Option
	result := make(map[string]string)
	missingFields := make([]string, 0, len(fields))

	// 優先從 L1 Memory 撈取
	for _, f := range fields {
		tempOpt := memOpt
		tempOpt.Key = fmt.Sprintf("%s:%s", memOpt.Key, f)

		if val, ok := m.Memory.Get(tempOpt); ok {
			if strVal, ok := val.(string); ok {
				result[f] = strVal
				continue
			}
		}
		// 如果 Memory 沒中，加入待補齊清單
		missingFields = append(missingFields, f)
	}

	// 如果 Memory 全部命中，直接回傳
	if len(missingFields) == 0 {
		return result, nil
	}

	// 呼叫 Redis 的 HMGetTakeCtx (L2 Redis) 補齊缺少的欄位
	opt.TTL = 0

	l2Res, err := rCache.HMGetTakeCtx(ctx, opt.Option, missingFields, loader)
	if err != nil {
		return nil, err
	}

	// 合併結果並回填 L1 Memory
	for f, val := range l2Res {
		result[f] = val

		// 回填 Memory
		fillOpt := memOpt
		fillOpt.Key = fmt.Sprintf("%s:%s", memOpt.Key, f)

		m.Memory.Set(fillOpt, val)
	}

	return result, nil
}

// MixHGetAllTakeCtx 提供針對 Hash 結構全部欄位的混合快取解決方案
// 流程：L1 (Memory) -> L2 (Redis HGetAll) -> Loader (資料來源)
func (m *Manager) MixHGetAllTakeCtx(ctx context.Context, opt MixOption, loader func() (map[string]interface{}, error)) (map[string]string, error) {
	if m.Memory == nil {
		return nil, apperr.New("待新增錯誤代碼", "Memory cache is not initialized")
	}

	rCache := m.Redis(opt.RedisName)
	if rCache == nil {
		return nil, apperr.New("待新增錯誤代碼", "Redis instance not found: "+opt.RedisName)
	}

	// 優先檢查本地記憶體 (L1 Memory)
	if val, ok := m.Memory.Get(opt.Option); ok {
		if mapVal, ok := val.(map[string]string); ok {
			return mapVal, nil
		}

		logc.Errorf(ctx, "MixHGetAllTakeCtx Memory 型別斷言失敗, key: %s, val: %v", opt.Key, val)
	}

	// Redis 不設過期時間
	opt.TTL = 0

	// 本地未命中，呼叫 Redis 的 HGetAllTakeCtx (L2 Redis)
	val, err := rCache.HGetAllTakeCtx(ctx, opt.Option, loader)
	if err != nil {
		return nil, err
	}

	// 回填 L1 Memory
	m.Memory.Set(opt.Option, val)

	return val, nil
}

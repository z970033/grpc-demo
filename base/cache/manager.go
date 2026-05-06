package cache

import (
	"context"
	"fmt"
	"grpc-demo/base/redis"
	"grpc-demo/pkg/apperr"
	"slices"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/sync/singleflight"
)

type (
	// Manager 是快取系統的進入點，負責管理各種儲存介質
	Manager struct {
		Memory MemoryCache
		redis  map[string]RedisCache
		sf     singleflight.Group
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

	// Singleflight 保護 Memory 未命中
	v, err, _ := m.sf.Do(opt.Key, func() (any, error) {
		// 回填 L1，使用獨立的 MemoryTTL
		memOpt := opt.Option

		// Double Check
		if val, ok := m.Memory.Get(memOpt); ok {
			if strVal, ok := val.(string); ok {
				return strVal, nil
			}
		}

		// 看是否有需要檢查的key
		m.applyCheckKeyTTL(ctx, rCache, opt, &memOpt)

		// 設定 Redis 時間
		opt.TTL = m.calculateRedisTTL(opt.RedisTTL)

		// 本地未命中，檢查 Redis (L2 Redis)
		val, err := rCache.TakeCtx(ctx, opt.Option, loader)
		if err != nil {
			return "", err
		}

		// 回填本地快取 (L1 Memory)
		if setOk := m.Memory.Set(memOpt, val); !setOk {
			logc.Errorf(ctx, "MixTakeCtx 回填 Memory 失敗, key: %s", memOpt.Key)
		}

		return val, nil
	})
	if err != nil {
		return "", err
	}

	str, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("value is not a string: %v", v)
	}

	return str, nil
}

// MixHGetTakeCtx 提供針對 Hash 結構單一欄位的混合快取解決方案
// 流程：L1 (Memory) -> L2 (Redis HGet) -> Loader (資料來源)
func (m *Manager) MixHGetTakeCtx(ctx context.Context, opt MixOption, field string, loader func() (string, error)) (string, error) {
	result, err := m.MixHMGetTakeCtx(ctx, opt, []string{field}, func() (map[string]string, error) {
		val, err := loader()
		if err != nil {
			return nil, err
		}

		return map[string]string{field: val}, nil
	})
	if err != nil {
		return "", err
	}

	return result[field], nil
}

// MixHMGetTakeCtx 提供針對 Hash 結構多個欄位的混合快取解決方案。
// 流程：L1 (Memory) 部分命中 -> L2 (Redis HMGet) 補齊缺失 -> Loader (資料來源) 最終備援
func (m *Manager) MixHMGetTakeCtx(ctx context.Context, opt MixOption, fields []string, loader func() (map[string]string, error)) (map[string]string, error) {
	if m.Memory == nil {
		return nil, apperr.New("待新增錯誤代碼", "Memory cache is not initialized")
	}

	memOpt := opt.Option

	// 優先從 L1 Memory 撈取
	result, missing, _ := m.getFromMemoryMap(memOpt, fields)
	if len(missing) == 0 {
		return result, nil
	}

	rCache := m.Redis(opt.RedisName)
	if rCache == nil {
		return nil, apperr.New("待新增錯誤代碼", "Redis instance not found: "+opt.RedisName)
	}

	// 先排序，避免key不相同
	sorted := append([]string(nil), fields...)
	slices.Sort(sorted)

	// 設定獨一lkey
	sfKey := m.Key(memOpt.Key, strings.Join(sorted, ","))

	v, err, _ := m.sf.Do(sfKey, func() (any, error) {
		// Double Check
		resultM, missing, mapVal := m.getFromMemoryMap(memOpt, fields)

		if len(missing) == 0 {
			return resultM, nil
		}

		// 看是否有需要檢查的key
		m.applyCheckKeyTTL(ctx, rCache, opt, &memOpt)

		// 設定 redis ttl
		opt.TTL = m.calculateRedisTTL(opt.RedisTTL)

		// 呼叫 Redis 的 HMGetTakeCtx (L2 Redis) 只補遺漏的
		l2Res, err := rCache.HMGetTakeCtx(ctx, opt.Option, missing, loader)
		if err != nil {
			return nil, err
		}

		// 補遺漏的進 mapVal，已存在的不覆蓋
		// 複製舊的 mapVal，不直接修改原始參考
		newMap := make(map[string]string, len(mapVal)+len(l2Res))
		for k, v := range mapVal {
			newMap[k] = v
		}

		for k, v := range l2Res {
			newMap[k] = v
			resultM[k] = v
		}

		// 合併結果並回填 L1 Memory
		memOpt.TTL = m.calculateMemoryTTL(opt.RedisTTL, memOpt.TTL)

		if setOk := m.Memory.Set(memOpt, newMap); !setOk {
			logc.Errorf(ctx, "MixHMGetTakeCtx 回填 Memory 失敗, key: %s, fields: %v", memOpt.Key, fields)
		}

		return resultM, nil
	})
	if err != nil {
		return nil, err
	}

	result, ok := v.(map[string]string)
	if !ok {
		return nil, fmt.Errorf("MixHMGetTakeCtx value is not a map[string]string: %v", v)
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

	v, err, _ := m.sf.Do(opt.Key, func() (any, error) {
		memOpt := opt.Option

		// Double Check
		if val, ok := m.Memory.Get(memOpt); ok {
			if mapVal, ok := val.(map[string]string); ok {
				return mapVal, nil
			}
		}

		// 看是否有需要檢查的key
		m.applyCheckKeyTTL(ctx, rCache, opt, &memOpt)

		// 設定 redis ttl
		opt.TTL = m.calculateRedisTTL(opt.RedisTTL)

		// 本地未命中，呼叫 Redis 的 HGetAllTakeCtx (L2 Redis)
		val, err := rCache.HGetAllTakeCtx(ctx, opt.Option, loader)
		if err != nil {
			return nil, err
		}

		// 回填 L1 Memory
		if setOk := m.Memory.Set(memOpt, val); !setOk {
			logc.Errorf(ctx, "MixHGetAllTakeCtx 回填 Memory 失敗, key: %s", opt.Key)
		}

		return val, nil
	})
	if err != nil {
		return nil, err
	}

	mapVal, ok := v.(map[string]string)
	if !ok {
		return nil, fmt.Errorf("MixHGetAllTakeCtx value is not a map[string]string: %v", v)
	}

	return mapVal, nil
}

func (m *Manager) getFromMemoryMap(memOpt Option, fields []string) (result map[string]string, missing []string, mapVal map[string]string) {
	result = make(map[string]string, len(fields))

	val, exists := m.Memory.Get(memOpt)
	if !exists {
		return result, fields, nil
	}

	mapVal, ok := val.(map[string]string)
	if !ok {
		logx.Errorf("Memory 型別斷言失敗, key: %s", memOpt.Key)
		return make(map[string]string), fields, nil
	}

	for _, f := range fields {
		if v, exists := mapVal[f]; exists {
			result[f] = v
		} else {
			missing = append(missing, f)
		}
	}

	return result, missing, mapVal
}

func (m *Manager) calculateMemoryTTL(redisTTL, defaultTTL time.Duration) time.Duration {
	// 規則 1: 如果 RedisTTL 沒有設定 (等於 0)，則使用預設的 Option.TTL
	if redisTTL == 0 {
		return defaultTTL
	}

	// 規則 2: 如果有設定 RedisTTL，Memory 則為其一半
	return redisTTL / 2
}

func (m *Manager) calculateRedisTTL(ttl time.Duration) time.Duration {
	// TTL 為 0 表示永不過期，直接回傳
	if ttl == 0 {
		return 0
	}

	now := time.Now()

	// 對齊到當前週期的起始點，再加上一個週期得到下一個過期時間點
	// 例如 TTL 為 10min，現在是 17:14:15
	// Truncate 後為 17:10:00，Add(ttl) 後為 17:20:00
	next := now.Truncate(ttl).Add(ttl)

	// 計算距離下一個週期的剩餘時間
	// 例如 17:20:00 - 17:14:15 = 5分45秒
	return next.Sub(now)
}

// applyCheckKeyTTL 檢查是否有 CheckKey 並動態調整 memOpt.TTL
func (m *Manager) applyCheckKeyTTL(ctx context.Context, rCache RedisCache, opt MixOption, memOpt *Option) {
	if opt.CheckKey == "" {
		return
	}

	check, err := rCache.GetCtx(ctx, opt.CheckKey)

	// redis.Nil 表示 key 不存在（背景已刷新完成），不需要降級
	if err != nil && !rCache.IsNotFound(err) {
		logc.Infof(ctx, "applyCheckKeyTTL 背景刷新中，降級 TTL, key: %s", opt.CheckKey)

		memOpt.TTL = 3 * time.Second

		return
	}

	// key 存在表示背景還在刷新中，降級
	if check != "" {
		memOpt.TTL = 3 * time.Second
	}
}

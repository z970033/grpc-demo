package redis

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	red "github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

var _ MSConn = (*MS)(nil)

type (
	// MS 表示一個帶有 Master/Slave 切換能力的 Redis 客戶端
	MS struct {
		master           *BaseRedis  // Master Redis
		slave            *BaseRedis  // Slave Redis
		onlySlave        bool        // 是否僅使用 Slave
		enableAutoSwitch bool        // 是否允許自動切換 Master/Slave
		forceMasterOnce  atomic.Bool // 本次操作是否強制使用 Master
	}

	// MSConn 定義 MS 的介面，包含 Conn 基本操作及自動切換控制
	MSConn interface {
		Conn
		SetAutoSwitch(enabled bool) // 設定是否啟用自動切換
		UseMasterOnce()             // 本次操作強制使用 Master
	}
)

// WithSlave 設置 Slave Redis，並啟用自動切換
func (s *MS) WithSlave(conf *BaseRedisConf, opts ...BaseOption) *MS {
	if s.master == nil {
		panic("尚未設置master，不能使用此func")
	}

	redisS, err := BaseNewRedis(conf, opts...)
	logx.Must(err)

	redisS.Source = roleSlave

	s.slave = redisS

	// 有 slave 了才開啟自動切換
	s.enableAutoSwitch = true

	return s
}

// autoSwitch 根據預設類型及自動切換設置，決定使用 Master 或 Slave
func (s *MS) autoSwitch(defaultType redisRole) (redis.RedisNode, error) {
	source := roleMaster

	// 若未強制使用 Master，且允許自動切換，則可能使用 Slave
	if !s.forceMasterOnce.Swap(false) && s.enableAutoSwitch && defaultType == roleSlave && s.slave != nil {
		source = roleSlave
	}

	if s.onlySlave && defaultType == roleMaster {
		panic(fmt.Sprintf(
			"autoSwitch 違規: 預設類型=%s, onlySlave=%t, 最終路由=%s",
			defaultType, s.onlySlave, source,
		))
	}

	return s.checkConn(source)
}

// SetAutoSwitch 設定是否啟用 Master/Slave 自動切換
func (s *MS) SetAutoSwitch(enabled bool) {
	if enabled && s.slave == nil {
		panic("尚未設置slave，無法開啟自動切換")
	}

	if !enabled && s.onlySlave {
		panic("尚未設置master，無法關閉自動切換")
	}

	s.enableAutoSwitch = enabled
}

// UseMasterOnce 本次操作強制使用 Master
func (s *MS) UseMasterOnce() {
	if s.onlySlave {
		panic("尚未設置master，不能使用此func")
	}

	s.forceMasterOnce.Store(true) // 原子設置
}

// checkConn 根據角色取得對應 Redis 連線
func (s *MS) checkConn(source redisRole) (redis.RedisNode, error) {
	if source == roleSlave {
		return getRedis(s.slave)
	}

	return getRedis(s.master)
}

// SetCtx 設定 key 的值，支援 context
func (s *MS) SetCtx(ctx context.Context, key, value string, ttl ...time.Duration) error {
	conn, err := s.autoSwitch(roleMaster)
	if err != nil {
		return err
	}

	var expiration time.Duration // 預設就是 0
	if len(ttl) > 0 {
		expiration = ttl[0]
	}

	return conn.Set(ctx, key, value, expiration).Err()
}

// GetCtx 取得 key 的值，支援 context
func (s *MS) GetCtx(ctx context.Context, key string) (string, error) {
	conn, err := s.autoSwitch(roleSlave)
	if err != nil {
		return "", err
	}

	val, err := conn.Get(ctx, key).Result()
	if err != nil {
		return "", err
	}

	return val, nil
}

// DelCtx 刪除一個或多個 key，返回刪除數量，支援 context
func (s *MS) DelCtx(ctx context.Context, keys ...string) (int, error) {
	conn, err := s.autoSwitch(roleMaster)
	if err != nil {
		return 0, err
	}

	v, err := conn.Del(ctx, keys...).Result()
	if err != nil {
		return 0, err
	}

	return int(v), nil
}

// TxPipeline returns a Redis transaction pipeline for executing multiple commands atomically.
func (s *MS) TxPipeline() (pipe redis.Pipeliner, err error) {
	conn, err := s.autoSwitch(roleMaster)
	if err != nil {
		return nil, err
	}

	return conn.TxPipeline(), nil
}

// GetOptions 回傳底層 go-redis client 的 Options
func (s *MS) GetOptions() (*red.Options, error) {
	// 測試中，還需要調整
	client, err := getClient(s.master)
	if err != nil {
		return nil, err
	}

	return client.Options(), nil
}

// HgetallCtx 取得全部hash
func (s *MS) HgetallCtx(ctx context.Context, key string) (map[string]string, error) {
	conn, err := s.autoSwitch(roleSlave)
	if err != nil {
		return nil, err
	}

	return conn.HGetAll(ctx, key).Result()
}

// HsetCtx 支援單一欄位、Map 或 Struct 寫入，並設定該 Key 的過期時間
// 用法1: HSetCtx(ctx, key, ttl, "field", "value")
// 用法2: HSetCtx(ctx, key, ttl, map[string]interface{}{...})
// 用法3: HSetCtx(ctx, key, ttl, someStruct)
func (s *MS) HsetCtx(ctx context.Context, key string, ttl time.Duration, values ...interface{}) error {
	conn, err := s.autoSwitch(roleMaster)
	if err != nil {
		return err
	}

	// 用 Pipeline 確保兩個指令一起執行
	_, err = conn.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.HSet(ctx, key, values...)

		if ttl > 0 {
			pipe.Expire(ctx, key, ttl)
		}

		return nil
	})

	return err
}

// HmGetCtx 取得 Redis hash 多個欄位，並轉為 map 回傳
func (s *MS) HmGetCtx(ctx context.Context, key string, fields ...string) (map[string]string, error) {
	if len(fields) == 0 {
		return map[string]string{}, nil
	}

	conn, err := s.autoSwitch(roleSlave)
	if err != nil {
		return nil, err
	}

	vals, err := conn.HMGet(ctx, key, fields...).Result()
	if err != nil {
		return nil, err
	}

	result := make(map[string]string, len(fields))
	hasValue := false

	for i, v := range vals {
		if v == nil {
			continue
		}

		str, ok := v.(string)
		if !ok {
			continue
		}

		result[fields[i]] = str
		hasValue = true
	}

	if !hasValue {
		return nil, redis.Nil
	}

	return result, nil
}

// HgetCtx 取得單一[hash]value
func (s *MS) HgetCtx(ctx context.Context, key, field string) (string, error) {
	conn, err := s.autoSwitch(roleSlave)
	if err != nil {
		return "", err
	}

	val, err := conn.HGet(ctx, key, field).Result()

	return val, err
}

// RPushCtx 將一個或多個值寫入列表 (List) 的尾端
func (s *MS) RPushCtx(ctx context.Context, key string, values ...interface{}) error {
	conn, err := s.autoSwitch(roleMaster)
	if err != nil {
		return err
	}

	return conn.RPush(ctx, key, values...).Err()
}

// IsNotFound 判斷錯誤是否為 Redis 的空結果 (Key 不存在)
func (s *MS) IsNotFound(err error) bool {
	return errors.Is(err, redis.Nil)
}

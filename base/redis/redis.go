package redis

import (
	"context"
	"fmt"
	"time"

	red "github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/breaker"
	"github.com/zeromicro/go-zero/core/errorx"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

const (
	defaultPingTimeout           = time.Second
	roleMaster         redisRole = "master"
	roleSlave          redisRole = "slave"
)

type (
	// Conn 定義 Redis 連線基本操作介面
	Conn interface {
		SetCtx(ctx context.Context, key, value string, ttl ...time.Duration) error
		GetCtx(ctx context.Context, key string) (string, error)
		DelCtx(ctx context.Context, keys ...string) (int, error)
		TxPipeline() (pipe redis.Pipeliner, err error)
		GetOptions() (*red.Options, error)
		HsetCtx(ctx context.Context, key string, ttl time.Duration, values ...interface{}) error
		HgetCtx(ctx context.Context, key, field string) (string, error)
		HmGetCtx(ctx context.Context, key string, fields ...string) (map[string]string, error)
		HgetallCtx(ctx context.Context, key string) (map[string]string, error)
		RPushCtx(ctx context.Context, key string, values ...interface{}) error
		IsNotFound(err error) bool
	}

	// BaseOption 定義自訂 Redis 參數的函數類型
	BaseOption func(r *BaseRedis)

	// BaseRedisConf 在 go-zero RedisConf 基礎上增加 DB 支援
	BaseRedisConf struct {
		redis.RedisConf
		//nolint:staticcheck // optional 是 go-zero 框架使用
		DB int `json:",optional"` // 新增 DB 欄位
		//nolint:staticcheck // 同上
		SlowLogThreshold time.Duration `json:",default=1s"` // 慢請求閾值，超過此時間記錄 slow log
	}

	// BaseRedis 封裝 Redis 連線配置與狀態
	BaseRedis struct {
		Addr             string
		Type             string
		User             string
		Pass             string
		DB               int
		SlowLogThreshold time.Duration
		Source           redisRole
		tls              bool
		brk              breaker.Breaker
		hooks            []redis.Hook
	}

	redisRole string
)

// BaseMustNewRedis 建立 Redis Master 連線，發生錯誤時直接 panic
func BaseMustNewRedis(conf *BaseRedisConf, opts ...BaseOption) *MS {
	redisM, err := BaseNewRedis(conf, opts...)
	logx.Must(err)

	redisM.Source = roleMaster

	return &MS{
		master:           redisM,
		enableAutoSwitch: false,
		onlySlave:        false,
	}
}

// BaseMustNewSlaveRedis 建立 Redis Slave 連線，發生錯誤時直接 panic
func BaseMustNewSlaveRedis(conf *BaseRedisConf, opts ...BaseOption) *MS {
	redisS, err := BaseNewRedis(conf, opts...)
	logx.Must(err)

	redisS.Source = roleSlave

	return &MS{
		slave:            redisS,
		enableAutoSwitch: true,
		onlySlave:        true,
	}
}

// BaseNewRedis 建立一個 BaseRedis 連線，可自訂選項，並檢查連線是否成功
func BaseNewRedis(conf *BaseRedisConf, opts ...BaseOption) (*BaseRedis, error) {
	if err := conf.Validate(); err != nil {
		return nil, err
	}

	if conf.Type == redis.ClusterType {
		opts = append([]BaseOption{Cluster()}, opts...)
	}

	if conf.User != "" {
		opts = append([]BaseOption{WithUser(conf.User)}, opts...)
	}

	if conf.Pass != "" {
		opts = append([]BaseOption{WithPass(conf.Pass)}, opts...)
	}

	if conf.Tls {
		opts = append([]BaseOption{WithTLS()}, opts...)
	}

	opts = append([]BaseOption{WithDB(conf.DB)}, opts...)
	opts = append([]BaseOption{WithSlowLogThreshold(conf.SlowLogThreshold)}, opts...)

	rds := baseNewRedis(conf.Host, opts...)
	if !conf.NonBlock {
		if err := rds.checkConnection(conf.PingTimeout); err != nil {
			return nil, errorx.Wrap(err, fmt.Sprintf("redis connect error, addr: %s", conf.Host))
		}
	}

	return rds, nil
}

func baseNewRedis(addr string, opts ...BaseOption) *BaseRedis {
	r := &BaseRedis{
		Addr: addr,
		Type: redis.NodeType,
		brk:  breaker.NewBreaker(),
	}

	for _, opt := range opts {
		opt(r)
	}

	return r
}

// Cluster customizes the given Redis as a cluster.
func Cluster() BaseOption {
	return func(r *BaseRedis) {
		r.Type = redis.ClusterType
	}
}

// WithUser customizes the given Redis with given username.
func WithUser(user string) BaseOption {
	return func(r *BaseRedis) {
		r.User = user
	}
}

// WithPass customizes the given Redis with given password.
func WithPass(pass string) BaseOption {
	return func(r *BaseRedis) {
		r.Pass = pass
	}
}

// WithTLS customizes the given Redis with TLS enabled.
func WithTLS() BaseOption {
	return func(r *BaseRedis) {
		r.tls = true
	}
}

// WithHook customizes the given Redis with given durationHook.
func WithHook(hook redis.Hook) BaseOption {
	return func(r *BaseRedis) {
		r.hooks = append(r.hooks, hook)
	}
}

// WithDB 設定 Redis 使用的 DB 索引
func WithDB(db int) BaseOption {
	return func(r *BaseRedis) {
		r.DB = db
	}
}

// WithSlowLogThreshold 設定 Redis 操作的慢日誌耗時門檻
func WithSlowLogThreshold(d time.Duration) BaseOption {
	return func(r *BaseRedis) {
		r.SlowLogThreshold = d
	}
}

func (s *BaseRedis) checkConnection(pingTimeout time.Duration) error {
	conn, err := getRedis(s)
	if err != nil {
		return err
	}

	timeout := defaultPingTimeout
	if pingTimeout > 0 {
		timeout = pingTimeout
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	return conn.Ping(ctx).Err()
}

func acceptable(err error) bool {
	return err == nil || errorx.In(err, red.Nil, context.Canceled)
}

func getRedis(r *BaseRedis) (redis.RedisNode, error) {
	switch r.Type {
	case redis.NodeType:
		return getClient(r)
	default:
		return nil, fmt.Errorf("redis type '%s' is not supported", r.Type)
	}
}

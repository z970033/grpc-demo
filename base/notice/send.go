package notice

import (
	"context"
	"encoding/json"
	"grpc-demo/base/redis"
)

// RedisPublisher 是一個 Publisher 的實作
type RedisPublisher struct {
	rdb redis.MSConn
}

var _ Publisher = (*RedisPublisher)(nil)

// NewRedisPublisher 建立一個以 Redis 為後端的通知發布者
func NewRedisPublisher(rdb redis.MSConn) *RedisPublisher {
	return &RedisPublisher{rdb: rdb}
}

// Publish 將通知事件寫入 Redis Queue
func (p *RedisPublisher) Publish(ctx context.Context, e *Event) error {
	if ctx == nil {
		ctx = context.Background()
	}

	data, err := json.Marshal(e)
	if err != nil {
		return err
	}

	return p.rdb.RPushCtx(ctx, TelegramKey, data)
}

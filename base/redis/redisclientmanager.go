package redis

import (
	"crypto/tls"
	"fmt"
	"io"

	red "github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/syncx"
)

const (
	maxRetries = 3
	idleConns  = 8
)

var (
	clientManager = syncx.NewResourceManager()
)

func getClient(r *BaseRedis) (*red.Client, error) {
	key := fmt.Sprintf("%s|db=%d|source=%s", r.Addr, r.DB, r.Source)

	val, err := clientManager.GetResource(key, func() (io.Closer, error) {
		var tlsConfig *tls.Config
		if r.tls {
			// #nosec G402 -- 內網 Redis 連線使用自簽憑證，略過驗證屬預期行為
			tlsConfig = &tls.Config{
				InsecureSkipVerify: true, // 略過憑證驗證
			}
		}

		store := red.NewClient(&red.Options{
			Addr:            r.Addr,
			Username:        r.User,
			Password:        r.Pass,
			DB:              r.DB,
			MaxRetries:      maxRetries,
			MinIdleConns:    idleConns,
			TLSConfig:       tlsConfig,
			DisableIdentity: true, // 關閉 CLIENT SETINFO
		})

		hooks := append([]red.Hook{newDurationHook(r.Addr, r.DB, r.Source), breakerHook{
			brk: r.brk,
		}}, r.hooks...)
		for _, hook := range hooks {
			store.AddHook(hook)
		}

		return store, nil
	})
	if err != nil {
		//nolint:wrapcheck // 我需要保留原始錯誤以供上層判斷
		return nil, err
	}

	client, ok := val.(*red.Client)
	if !ok {
		return nil, fmt.Errorf("unexpected redis client type: %T", val)
	}

	return client, nil
}

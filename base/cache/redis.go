package cache

import (
	"context"
	"fmt"
	"grpc-demo/base/redis"

	"golang.org/x/sync/singleflight"
)

type (
	// RedisCache 定義了 Redis 快取層的標準介面
	RedisCache interface {
		redis.MSConn
		TakeCtx(ctx context.Context, option Option, loader func() (string, error)) (string, error)
		HTakeCtx(ctx context.Context, option Option, loader func() (map[string]interface{}, error)) (map[string]string, error)
	}

	// RedisMs 實作了 RedisCache 介面，封裝了常用的快取保護機制
	RedisMs struct {
		redis.MSConn
		sf singleflight.Group
	}
)

var _ RedisCache = (*RedisMs)(nil)

// NewRedisCache 建立一個新的 Redis 快取實例
func NewRedisCache(conn redis.MSConn) RedisCache {
	return &RedisMs{
		MSConn: conn,
	}
}

// TakeCtx 是針對 String 結構的快取存取實作
func (r *RedisMs) TakeCtx(ctx context.Context, option Option, loader func() (string, error)) (string, error) {
	val, err := r.GetCtx(ctx, option.Key)

	if !r.IsNotFound(err) && err == nil {
		return val, nil // 直接回傳快取字串
	}

	// Singleflight 避免緩衝擊穿
	// 注意：v 的型別會是 any，因為 sf.Do 的定義，但我們知道它是 string
	v, err, _ := r.sf.Do(option.Key, func() (any, error) {
		// Double Check
		val, iErr := r.GetCtx(ctx, option.Key)
		if iErr == nil {
			return val, nil
		}

		// 3️⃣ 執行 loader (強迫回傳 string)
		data, iErr := loader()
		if iErr != nil {
			return "", iErr
		}

		// 這裡 data 已經確定是 string 了，直接存
		if sErr := r.SetCtx(ctx, option.Key, data, option.TTL); sErr != nil {
			// 如果快取寫入失敗，我們選擇回傳 data 但帶上這個錯誤
			// 這樣上層 Logic 就能透過 err 發現 Redis 有問題
			return data, sErr
		}

		return data, nil
	})

	// 將 any 斷言回 string
	if res, ok := v.(string); ok {
		return res, err
	}

	return "", err
}

// HTakeCtx 是針對 Hash 結構的快取存取實作
func (r *RedisMs) HTakeCtx(ctx context.Context, option Option, loader func() (map[string]interface{}, error)) (map[string]string, error) {
	val, err := r.HgetallCtx(ctx, option.Key)
	if !r.IsNotFound(err) && err == nil && len(val) > 0 {
		return val, nil
	}

	// Singleflight 避免緩衝擊穿
	v, err, _ := r.sf.Do(option.Key, func() (any, error) {
		// Double Check
		val, iErr := r.HgetallCtx(ctx, option.Key)
		if iErr == nil && len(val) > 0 {
			return val, nil
		}

		// 執行 loader
		data, iErr := loader()
		if iErr != nil {
			return nil, iErr
		}

		// 寫入快取
		if hErr := r.HsetCtx(ctx, option.Key, option.TTL, data); hErr != nil {
			return data, hErr
		}

		return data, nil
	})

	if v == nil {
		return nil, err
	}

	// 斷言回正確型別
	// loader 回傳 map[string]interface{} 會存成這個
	if res, ok := v.(map[string]interface{}); ok {
		result := make(map[string]string, len(res))
		for k, v := range res {
			result[k] = fmt.Sprintf("%v", v)
		}

		return result, err
	}

	// HGetAll 讀到快取回傳這個
	if res, ok := v.(map[string]string); ok {
		return res, err
	}

	return nil, err
}

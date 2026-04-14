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
		HGetTakeCtx(ctx context.Context, option Option, field string, loader func() (string, error)) (string, error)
		HMGetTakeCtx(ctx context.Context, option Option, fields []string, loader func() (map[string]string, error)) (map[string]string, error)
		HGetAllTakeCtx(ctx context.Context, option Option, loader func() (map[string]interface{}, error)) (map[string]string, error)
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

// HGetTakeCtx 針對 Hash 中的「單一欄位」進行快取存取
func (r *RedisMs) HGetTakeCtx(ctx context.Context, option Option, field string, loader func() (string, error)) (string, error) {
	// 1. 只拿一個 field
	val, err := r.HgetCtx(ctx, option.Key, field)

	if !r.IsNotFound(err) && err == nil {
		return val, nil
	}

	v, err, _ := r.sf.Do(fmt.Sprintf("%s:%s", option.Key, field), func() (any, error) {
		// Double Check
		iVal, iErr := r.HgetCtx(ctx, option.Key, field)
		if iErr == nil {
			return iVal, nil
		}

		data, lErr := loader()
		if lErr != nil {
			return "", lErr
		}

		// 寫入單個 field
		// 注意：這裡 HsetCtx 的 data 傳入 map[string]interface{}{field: data}
		if sErr := r.HsetCtx(ctx, option.Key, option.TTL, map[string]interface{}{field: data}); sErr != nil {
			return data, sErr
		}

		return data, nil
	})

	if v == nil {
		return "", err
	}

	if res, ok := v.(string); ok {
		return res, err
	}

	return "", err
}

// HMGetTakeCtx 針對 Hash 中的「多個特定欄位」進行快取存取
func (r *RedisMs) HMGetTakeCtx(ctx context.Context, option Option, fields []string, loader func() (map[string]string, error)) (map[string]string, error) {
	// 先嘗試從快取讀取
	val, err := r.HmGetCtx(ctx, option.Key, fields...)
	if err == nil {
		return val, nil
	}

	// Singleflight
	v, err, _ := r.sf.Do(option.Key, func() (any, error) {
		// Double Check
		iVal, iErr := r.HmGetCtx(ctx, option.Key, fields...)
		if iErr == nil {
			return iVal, nil
		}

		// 執行 loader
		data, lErr := loader()
		if lErr != nil {
			return nil, lErr
		}

		// 寫入快取
		if sErr := r.HsetCtx(ctx, option.Key, option.TTL, data); sErr != nil {
			return data, sErr
		}

		return data, nil
	})

	if v == nil {
		return nil, err
	}

	if res, ok := v.(map[string]string); ok {
		return res, err
	}

	return nil, err
}

// HGetAllTakeCtx 是針對 Hash 結構的快取存取實作 (獲取全部欄位)
func (r *RedisMs) HGetAllTakeCtx(ctx context.Context, option Option, loader func() (map[string]interface{}, error)) (map[string]string, error) {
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

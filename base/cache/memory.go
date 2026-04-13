package cache

import (
	"context"
	"time"

	"github.com/maypok86/otter/v2"
	"github.com/zeromicro/go-zero/core/logc"
)

const (
	// defaultTTL 預設秒數
	defaultTTL = 30 * time.Second
)

type (
	// MemoryCache 定義標準快取行為介面，便於未來替換不同底層套件
	MemoryCache interface {
		Take(ctx context.Context, option Option, loader func() (any, error)) (any, error)
		Get(option Option) (any, bool)
		Set(option Option, value any) bool
		Delete(option Option) bool
	}

	// Memory 實作 MemoryCache 介面，底層使用高效能的 Otter 套件
	Memory struct {
		cache *otter.Cache[string, *OtterItem]
	}

	// OtterItem 封裝存入快取的資料結構，包含原始資料與該項目的自定義 TTL
	OtterItem struct {
		Data   any
		Expire time.Duration
	}

	// ExpiryCalculator 實作 Otter 的自定義過期策略 (Costum Expiry)
	ExpiryCalculator struct{}
)

var _ MemoryCache = (*Memory)(nil)

// NewMemory 初始化 Memory 結構體
func NewMemory(limit int) *Memory {
	memory := otter.Must(&otter.Options[string, *OtterItem]{
		MaximumSize:      limit,
		ExpiryCalculator: ExpiryCalculator{},
		OnDeletion: func(entry otter.DeletionEvent[string, *OtterItem]) {
			logc.Infof(context.Background(), "key=%s 被刪除，原因=%s\n", entry.Key, entry.Cause)
		},
	})

	return &Memory{
		cache: memory,
	}
}

// Take 嘗試取得快取，若發生 Cache Miss 則執行 loader 並將結果回填至快取
func (m *Memory) Take(ctx context.Context, option Option, loader func() (any, error)) (any, error) {
	val, err := m.cache.Get(ctx, option.Key, otter.LoaderFunc[string, *OtterItem](
		func(_ context.Context, _ string) (*OtterItem, error) {
			data, err := loader()
			if err != nil {
				return nil, err
			}

			return &OtterItem{
				Data:   data,
				Expire: option.TTL,
			}, nil
		},
	))
	if err != nil {
		logc.Errorf(ctx, "MemoryCache Take Error [Key: %s]: %v", option.Key, err)
		return nil, err
	}

	return val.Data, nil
}

// Get 僅查詢快取是否存在
func (m *Memory) Get(option Option) (any, bool) {
	v, ok := m.cache.GetIfPresent(option.Key)
	if !ok {
		return nil, false
	}

	return v.Data, ok
}

// Set 強制寫入或更新快取項目
func (m *Memory) Set(option Option, value any) bool {
	_, ok := m.cache.Set(option.Key, &OtterItem{
		Data:   value,
		Expire: option.TTL,
	})

	return ok
}

// Delete 主動讓特定的快取項目失效
func (m *Memory) Delete(option Option) bool {
	_, ok := m.cache.Invalidate(option.Key)

	return ok
}

// ExpireAfterCreate 決定項目被創建時的過期時間
func (ExpiryCalculator) ExpireAfterCreate(entry otter.Entry[string, *OtterItem]) time.Duration {
	ttl := defaultTTL

	if entry.Value.Expire > 0 {
		ttl = entry.Value.Expire
	}

	// [時間對齊邏輯] 計算當前時間到下一個週期開始的剩餘時間
	// 例如 TTL 為 30s，現在是 15:00:10，則會回傳 20s，讓它在 15:00:30 過期
	now := time.Now().UnixNano()

	// interval 轉成 nanosecond
	i := int64(ttl)

	// 計算剩餘時間
	remain := i - (now % i)

	return time.Duration(remain)
}

// ExpireAfterUpdate 決定項目被更新後的新過期時間
func (ExpiryCalculator) ExpireAfterUpdate(entry otter.Entry[string, *OtterItem], oldValue *OtterItem) time.Duration {
	if ttl := entry.Value.Expire; ttl > 0 {
		return ttl
	}

	return oldValue.Expire // 或 entry.ExpiresAfter() 保持舊 TTL
}

// ExpireAfterRead 決定項目每次被讀取後是否延長壽命 (這裡保持原樣，不延長)
func (ExpiryCalculator) ExpireAfterRead(entry otter.Entry[string, *OtterItem]) time.Duration {
	return entry.ExpiresAfter()
}

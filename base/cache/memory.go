package cache

import (
	"context"
	"fmt"
	"grpc-demo/base/cache/monitor"
	"grpc-demo/base/notice"
	"os"
	"sync"
	"time"

	"github.com/maypok86/otter/v2"
	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/sync/singleflight"
)

const (
	// defaultTTL 預設秒數
	defaultTTL = 30 * time.Second

	// LongTermTTL 長時間（設定為一年），用於模擬永不過期
	// 若未來需求變動（例如改為兩年或更長），只需在此處修改
	LongTermTTL = 24 * 365 * time.Hour

	// 50% 停止寫入
	memoryWarningThreshold = 0.5

	// 80% 強制寫入時告警
	memoryCriticalThreshold = 0.8
)

// getHostname 取得當前主機名稱
var getHostname = sync.OnceValue(func() string {
	hostname, err := os.Hostname()
	if err != nil {
		logx.Errorf("getHostname err:%s", err.Error())
		hostname = "取不到主機名"
	}

	return hostname
})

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
		cache   *otter.Cache[string, *OtterItem]
		monitor monitor.Monitor
		sf      singleflight.Group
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
		cache:   memory,
		monitor: monitor.NewMonitor(),
	}
}

// Take 嘗試取得快取，若發生 Cache Miss 則執行 loader 並將結果回填至快取
func (m *Memory) Take(ctx context.Context, option Option, loader func() (any, error)) (any, error) {
	if val, ok := m.Get(option); ok {
		return val, nil
	}

	// Singleflight 防止快取擊穿
	v, err, _ := m.sf.Do(option.Key, func() (any, error) {
		// Double Check
		if val, ok := m.Get(option); ok {
			return val, nil
		}

		data, err := loader()
		if err != nil {
			return nil, err
		}

		if setOk := m.Set(option, data); !setOk {
			logc.Errorf(ctx, "Take 回填 Memory 失敗, key: %s", option.Key)
		}

		return data, nil
	})
	if err != nil {
		logc.Errorf(ctx, "MemoryCache Take Error [Key: %s]: %v", option.Key, err)
		return nil, err
	}

	return v, nil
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
	if m.monitor.IsEnabled() {
		usage, err := m.monitor.GetUsage()
		if err != nil {
			logx.Errorf("記憶體監控失敗: %v", err)
		} else {
			if option.ForceWrite {
				// 強制寫入，但超過 80% 發送告警
				if usage >= memoryCriticalThreshold {
					// 發送 TG 告警
					notice.Warning.Send(context.Background(), "Memory 記憶體告警", fmt.Sprintf("Pod: %s，記憶體使用率已達 %.1f%%，強制寫入 key: %s", getHostname(), usage*100, option.Key))
				}
			} else if usage >= memoryWarningThreshold {
				// 非強制，超過 50% 拒絕寫入
				return false
			}
		}
	}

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
	return calculateTTL(entry.Value.Expire)
}

// ExpireAfterUpdate 決定項目被更新後的新過期時間
func (ExpiryCalculator) ExpireAfterUpdate(entry otter.Entry[string, *OtterItem], _ *OtterItem) time.Duration {
	return calculateTTL(entry.Value.Expire)
}

// ExpireAfterRead 決定項目每次被讀取後是否延長壽命 (這裡保持原樣，不延長)
func (ExpiryCalculator) ExpireAfterRead(entry otter.Entry[string, *OtterItem]) time.Duration {
	return entry.ExpiresAfter()
}

func calculateTTL(expire time.Duration) time.Duration {
	// 預設使用 defaultTTL，若有設定則使用自訂 TTL
	ttl := defaultTTL
	if expire > 0 {
		ttl = expire
	}

	now := time.Now()

	// Truncate 對齊到當前週期的起始點
	// 例如 TTL 為 1min，現在是 10:05:40，Truncate 後為 10:05:00
	// Add(ttl) 後為 10:06:00，即下一個週期的起始點
	next := now.Truncate(ttl).Add(ttl)

	// 計算距離下一個週期的剩餘時間
	// 例如 10:06:00 - 10:05:40 = 20s
	return next.Sub(now)
}

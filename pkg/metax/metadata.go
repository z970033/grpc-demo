package metax

import (
	"context"
	"strings"

	"google.golang.org/grpc/metadata"
)

const (
	// HeaderXFrom 自定義Header
	HeaderXFrom = "x-from"
	// HeaderXGW 將 http header 帶入的前綴
	HeaderXGW = "x-gw"
	// GatewayPrefix 轉換原生 Header 後的前綴
	GatewayPrefix = "gateway-"
)

// MD 定義了一個方便操作的結構
type MD struct {
	md metadata.MD
}

// FromContext 從 Context 中提取封裝好的 MD
func FromContext(ctx context.Context) *MD {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return &MD{md: metadata.New(nil)}
	}

	return &MD{md: md}
}

// GetXFrom 取得 x-from
func (m *MD) GetXFrom() string {
	return m.get(HeaderXFrom)
}

// Header 取得自定義相關 header 資料
func (m *MD) Header(key string) string {
	return m.get(HeaderXGW + "-" + key)
}

// Cookie 取得自定義相關 cookie 資料
func (m *MD) Cookie(key string) string {
	vals := m.md.Get(HeaderXGW + "-cookie")
	if len(vals) == 0 {
		return ""
	}

	cookies := strings.Split(vals[0], ";")
	for _, c := range cookies {
		kv := strings.SplitN(strings.TrimSpace(c), "=", 2)
		if len(kv) == 2 && kv[0] == key {
			return kv[1]
		}
	}

	return ""
}

// GetGatewayHeader 取得被 Gateway 轉換過的原始 HTTP Header
// 例如 HTTP 傳 User-Agent，這裡傳 "user-agent"
func (m *MD) GetGatewayHeader(key string) string {
	// 嘗試取原名或是加了前綴的名字
	val := m.get(key)
	if val == "" {
		val = m.get(GatewayPrefix + key)
	}

	return val
}

// get 內部通用的取值邏輯
func (m *MD) get(key string) string {
	key = strings.ToLower(key)
	if vals := m.md.Get(key); len(vals) > 0 {
		return vals[0]
	}

	return ""
}

// Raw 暴露原始的 metadata.MD
func (m *MD) Raw() metadata.MD {
	return m.md
}

// HasMetadata 檢查是否有任何 Metadata 存在
func (m *MD) HasMetadata() bool {
	// 這裡同時判斷了 nil 與 len
	return len(m.md) > 0
}

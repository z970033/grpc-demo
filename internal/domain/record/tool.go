package record

import (
	"fmt"
	"net"
)

// ExpandIPv6 將縮寫的 IPv6 位址展開為完整格式 (如 2001:db8::1 -> 2001:0db8:0000:0000:0000:0000:0000:0001)
// 若為 IPv4 則維持不變
func ExpandIPv6(ipStr string) string {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return ipStr
	}

	// 如果是 IPv4，ip.To4() 會返回非空
	if ip.To4() != nil {
		return ipStr
	}

	// 展開 IPv6 (16 bytes -> 8 groups of 4 hex digits)
	return fmt.Sprintf("%02x%02x:%02x%02x:%02x%02x:%02x%02x:%02x%02x:%02x%02x:%02x%02x:%02x%02x",
		ip[0], ip[1], ip[2], ip[3], ip[4], ip[5], ip[6], ip[7],
		ip[8], ip[9], ip[10], ip[11], ip[12], ip[13], ip[14], ip[15])
}

// CompressIPv6 將完整格式的 IPv6 位址縮寫 (如 2001:0db8:0000:0000:0000:0000:0000:0001 -> 2001:db8::1)
// 若為 IPv4 則維持不變
func CompressIPv6(ipStr string) string {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return ipStr
	}

	return ip.String()
}

// Unique 去除重複
func Unique[T comparable](items []T) []T {
	seen := make(map[T]struct{}, len(items))
	result := make([]T, 0, len(items))

	for _, item := range items {
		if _, ok := seen[item]; ok {
			continue
		}

		seen[item] = struct{}{}
		result = append(result, item)
	}

	return result
}

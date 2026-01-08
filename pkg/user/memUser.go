package user

import (
	"context"
	"errors"
)

// MemUser 結構，小寫欄位封裝
type (
	// context key
	memKeyType struct{}

	// MemUser 結構，小寫欄位封裝
	MemUser struct {
		id     string
		hallID uint64
		device string
		lang   string
		level  string
		system System
	}

	// System 體系
	System struct {
		Sc string // 大股東ID
		C  string // 股東ID
		Sa string // 總代理ID
		A  string // 代理ID
	}
)

// MemCtxKey 是 context 存放 MemUser 的 key
var MemCtxKey = memKeyType{}

// NewMem 建立新的 MemUser 實例
func NewMem(id, device, lang, level string, hallID uint64, system System) *MemUser {
	return &MemUser{
		id:     id,
		hallID: hallID,
		device: device,
		lang:   lang,
		level:  level,
		system: system,
	}
}

// GetMemUserFromContext 從 context 取得 MemUser
func GetMemUserFromContext(ctx context.Context) (*MemUser, error) {
	u, ok := ctx.Value(MemCtxKey).(*MemUser)
	if !ok || u == nil {
		return nil, errors.New("user not found in context")
	}

	return u, nil
}

// ID 回傳使用者的 ID
func (u *MemUser) ID() string { return u.id }

// HallID 回傳廳主編號
func (u *MemUser) HallID() uint64 { return u.hallID }

// Device 回傳使用者裝置
func (u *MemUser) Device() string { return u.device }

// Lang 回傳使用者語系
func (u *MemUser) Lang() string { return u.lang }

// Level 回傳使用者層級
func (u *MemUser) Level() string { return u.level }

// System 回傳使用者所屬體系
func (u *MemUser) System() System { return u.system }

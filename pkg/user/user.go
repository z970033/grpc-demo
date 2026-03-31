package user

import (
	"context"
	"errors"
)

// context key
type keyType struct{}

// CtxKey 是 context 存放 User 的 key
var CtxKey = keyType{}

// User 結構，小寫欄位封裝
type User struct {
	id    string
	name  string
	level string
	lang  string
	ip    string
}

// New 建立新的 User 實例
func New(id, name, level, lang, ip string) *User {
	return &User{
		id:    id,
		name:  name,
		level: level,
		lang:  lang,
		ip:    ip,
	}
}

// GetFromContext 從 context 取得 User
func GetFromContext(ctx context.Context) (*User, error) {
	u, ok := ctx.Value(CtxKey).(*User)
	if !ok || u == nil {
		return nil, errors.New("user not found in context")
	}

	return u, nil
}

// ID 回傳使用者的 ID
func (u *User) ID() string { return u.id }

// Name 回傳使用者的名稱
func (u *User) Name() string { return u.name }

// Level 回傳使用者等級(控/管端)
func (u *User) Level() string { return u.level }

// Lang 回傳使用者語系
func (u *User) Lang() string { return u.lang }

// IP 回傳使用者 IP
func (u *User) IP() string { return u.ip }

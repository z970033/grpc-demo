package notice

import "context"

// Publisher 定義「通知發送者」的介面
type Publisher interface {
	Publish(ctx context.Context, event *Event) error
}

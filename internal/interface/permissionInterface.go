package provider

import (
	"context"
	"grpc-demo/internal/domain/permission"
)

// Permission 權限介面宣告
type Permission interface {
	GetCtlPermissionList(ctx context.Context, data permission.Query) (map[permission.Module]permission.Action, error)
	GetAgPermissionList(ctx context.Context, data permission.Query) (map[permission.Module]permission.Action, error)
}

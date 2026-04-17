package interceptor

import (
	"context"
	"fmt"
	"grpc-demo/internal/domain/errorcode"
	"grpc-demo/internal/domain/permission"
	provider "grpc-demo/internal/interface"

	"grpc-demo/pkg/apperr"
	"grpc-demo/pkg/metax"
	"grpc-demo/pkg/user"

	"github.com/go-resty/resty/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type (
	// 子權限
	subPermission struct {
		module    permission.Module
		checkRead bool // 是否檢查 read
		checkEdit bool // 是否檢查 edit
	}
)

var (
	// 定義需要略過的白名單
	// 範例："/{package}.{service}/{rpc}": {}
	skippedMethods = map[string]struct{}{}

	// 子權限驗證
	subCheckList = map[string]subPermission{}
)

func init() {
	for method, sub := range subCheckList {
		if !sub.checkRead && !sub.checkEdit {
			panic(fmt.Sprintf("subCheckList[%s] 沒有設定 checkRead 或 checkEdit", method))
		}
	}
}

// PermissionInterceptor 權限攔截器
func PermissionInterceptor(providerPermission provider.Permission, module permission.Module) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		if _, skipped := skippedMethods[info.FullMethod]; skipped {
			return handler(ctx, req)
		}

		md := metax.FromContext(ctx)

		// 準備查詢資料
		u, err := user.GetFromContext(ctx)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "user info missing")
		}

		permName, ok := permission.AllList[module]
		if !ok {
			return nil, apperr.ToGrpcStatus(apperr.New(errorcode.PermissionDenied, "權限不足"), codes.InvalidArgument)
		}

		data := permission.Query{
			ID:   u.ID(),
			List: map[permission.Module]string{module: permName},
		}

		// 根據請求檢查子權限
		sub, isSubCheck := subCheckList[info.FullMethod]

		if isSubCheck {
			permName, ok := permission.AllList[sub.module]
			if ok {
				data.List[sub.module] = permName
			}
		}

		// 根據來源直接獲取權限
		var permissionMap map[permission.Module]permission.Action

		source := md.Header("source")
		switch source {
		case "ctl":
			permissionMap, err = providerPermission.GetCtlPermissionList(ctx, data)
		case "ag":
			permissionMap, err = providerPermission.GetAgPermissionList(ctx, data)
		default:
			return nil, apperr.ToGrpcStatus(apperr.New(errorcode.PermissionDenied, "權限不足"), codes.InvalidArgument)
		}

		if err != nil {
			return nil, apperr.ToGrpcStatus(apperr.New(errorcode.PermissionDenied, "權限不足"), codes.InvalidArgument)
		}

		// 權限檢查
		perm, exists := permissionMap[module]
		if !exists {
			return nil, apperr.ToGrpcStatus(apperr.New(errorcode.PermissionDenied, "權限不足"), codes.InvalidArgument)
		}

		// 決定權限類型：GET 為 read，其他為 edit
		hasPermission := perm.Edit
		if md.GetGatewayHeader("method") == resty.MethodGet {
			hasPermission = perm.Read
		}

		if !hasPermission {
			return nil, apperr.ToGrpcStatus(apperr.New(errorcode.PermissionDenied, "權限不足"), codes.InvalidArgument)
		}

		// 檢查子權限
		if isSubCheck {
			// 權限檢查
			perm, exists := permissionMap[sub.module]
			if !exists {
				return nil, apperr.ToGrpcStatus(apperr.New(errorcode.PermissionDenied, "權限不足"), codes.InvalidArgument)
			}

			if sub.checkRead && !perm.Read {
				return nil, apperr.ToGrpcStatus(apperr.New(errorcode.PermissionDenied, "權限不足"), codes.InvalidArgument)
			}

			if sub.checkEdit && !perm.Edit {
				return nil, apperr.ToGrpcStatus(apperr.New(errorcode.PermissionDenied, "權限不足"), codes.InvalidArgument)
			}
		}

		// 權限通過，執行原始業務邏輯
		return handler(ctx, req)
	}
}

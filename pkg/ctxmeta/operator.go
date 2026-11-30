// Package ctxmeta 传递跨 gRPC 调用的控制台操作人信息。
package ctxmeta

import (
	"context"
	"strconv"

	"google.golang.org/grpc/metadata"
)

const operatorIDKey = "x-operator-id"

// WithOperatorID 把操作人 ID 写入 outgoing gRPC metadata。
func WithOperatorID(ctx context.Context, operatorID int64) context.Context {
	if operatorID <= 0 {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, operatorIDKey, strconv.FormatInt(operatorID, 10))
}

// OperatorID 从 incoming gRPC metadata 读取操作人 ID；缺失返回 0。
func OperatorID(ctx context.Context) int64 {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return 0
	}
	values := md.Get(operatorIDKey)
	if len(values) == 0 {
		return 0
	}
	id, err := strconv.ParseInt(values[0], 10, 64)
	if err != nil || id <= 0 {
		return 0
	}
	return id
}

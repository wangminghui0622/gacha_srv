package gameimpl

import (
	"context"
	"errors"

	"gacha_srv/app/play/internal/modes"
	"gacha_srv/app/play/internal/playpool"
	"gacha_srv/app/play/internal/svc"
	"gacha_srv/app/play/play"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

// RetirePlayPool 下架赏池：状态置 OFFLINE，运行态停止展示；可再次生效。
func RetirePlayPool(ctx context.Context, svcCtx *svc.ServiceContext, in *play.RetirePlayPoolReq) (*play.RetirePlayPoolResp, error) {
	if in.PoolId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "poolId 非法")
	}
	err := svcCtx.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cat playpool.CatalogRow
		if err := tx.Where("id = ?", in.PoolId).First(&cat).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return status.Error(codes.InvalidArgument, "赏池不存在")
			}
			return err
		}
		if cat.Status == playpool.StatusVoid {
			return nil
		}
		if err := playpool.SetStatus(tx, in.PoolId, playpool.StatusOffline, "", 0); err != nil {
			return err
		}
		ops, ok := modes.Runtime(cat.Mode)
		if !ok {
			return status.Error(codes.InvalidArgument, "未知玩法")
		}
		return ops.Disable(tx, in.PoolId)
	})
	if err != nil {
		return nil, err
	}
	return &play.RetirePlayPoolResp{Status: "OFFLINE"}, nil
}

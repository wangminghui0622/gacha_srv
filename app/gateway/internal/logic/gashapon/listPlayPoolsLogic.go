// Code scaffolded by goctl. Safe to edit.
package gashapon

import (
	"context"

	"gacha_srv/app/gateway/internal/svc"
	"gacha_srv/app/gateway/internal/types"
	playClient "gacha_srv/app/play/playClient"
	"gacha_srv/pkg/utils/errorx"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPlayPoolsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListPlayPoolsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPlayPoolsLogic {
	return &ListPlayPoolsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// ListPlayPools 已上线玩法池列表（当前用于首页/吉祥赏入口解析真实 configId）。
func (l *ListPlayPoolsLogic) ListPlayPools(req *types.ListPlayPoolsReq) (*types.ListPlayPoolsResp, error) {
	pageSize := req.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 100
	}
	r, err := l.svcCtx.PlayRpc.ListPlayPools(l.ctx, &playClient.ListPlayPoolsReq{
		Mode:     req.Mode,
		PageSize: pageSize,
	})
	if err != nil {
		l.Errorf("ListPlayPools failed, err: %v", err)
		return nil, errorx.FromError(err)
	}
	items := make([]types.PlayPoolSummaryItem, 0, len(r.Items))
	for _, item := range r.Items {
		items = append(items, types.PlayPoolSummaryItem{
			PoolId:      item.PoolId,
			Mode:        item.Mode,
			Name:        item.Name,
			Status:      item.Status,
			PublishedAt: item.PublishedAt,
		})
	}
	return &types.ListPlayPoolsResp{Items: items}, nil
}

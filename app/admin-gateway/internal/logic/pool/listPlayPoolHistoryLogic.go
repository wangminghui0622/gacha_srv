// Code scaffolded by goctl. Safe to edit.
package pool

import (
	"context"

	"gacha_srv/app/admin-gateway/internal/svc"
	"gacha_srv/app/play/play"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPlayPoolHistoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListPlayPoolHistoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPlayPoolHistoryLogic {
	return &ListPlayPoolHistoryLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// ListPlayPoolHistory 查询统一玩赏池修改历史（gacha.pool:read）。
func (l *ListPlayPoolHistoryLogic) ListPlayPoolHistory(req *play.ListPlayPoolHistoryReq) (*play.ListPlayPoolHistoryResp, error) {
	return l.svcCtx.PlayRpc.ListPlayPoolHistory(l.ctx, req)
}

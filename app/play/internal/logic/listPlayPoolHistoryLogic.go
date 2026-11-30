package logic

import (
	"context"

	"gacha_srv/app/play/internal/gameimpl"
	"gacha_srv/app/play/internal/svc"
	"gacha_srv/app/play/play"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPlayPoolHistoryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListPlayPoolHistoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPlayPoolHistoryLogic {
	return &ListPlayPoolHistoryLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListPlayPoolHistoryLogic) ListPlayPoolHistory(in *play.ListPlayPoolHistoryReq) (*play.ListPlayPoolHistoryResp, error) {
	return gameimpl.ListPlayPoolHistory(l.ctx, l.svcCtx, in)
}

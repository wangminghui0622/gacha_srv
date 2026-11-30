package logic

import (
	"context"

	"gacha_srv/app/play/internal/gameimpl"
	"gacha_srv/app/play/internal/svc"
	"gacha_srv/app/play/play"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPlayPoolLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetPlayPoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPlayPoolLogic {
	return &GetPlayPoolLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetPlayPoolLogic) GetPlayPool(in *play.GetPlayPoolReq) (*play.GetPlayPoolResp, error) {
	return gameimpl.GetPlayPool(l.ctx, l.svcCtx, in)
}

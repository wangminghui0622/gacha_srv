package logic

import (
	"context"

	"gacha_srv/app/play/internal/gameimpl"
	"gacha_srv/app/play/internal/svc"
	"gacha_srv/app/play/play"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreatePlayPoolLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreatePlayPoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePlayPoolLogic {
	return &CreatePlayPoolLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ---- 统一赏池/奖品（所有玩法共用）----
func (l *CreatePlayPoolLogic) CreatePlayPool(in *play.CreatePlayPoolReq) (*play.CreatePlayPoolResp, error) {
	return gameimpl.CreatePlayPool(l.ctx, l.svcCtx, in)
}

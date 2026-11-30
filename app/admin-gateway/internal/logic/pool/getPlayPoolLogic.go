// Code scaffolded by goctl. Safe to edit.
package pool

import (
	"context"

	"gacha_srv/app/admin-gateway/internal/svc"
	"gacha_srv/app/play/play"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPlayPoolLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetPlayPoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPlayPoolLogic {
	return &GetPlayPoolLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetPlayPoolLogic) GetPlayPool(req *play.GetPlayPoolReq) (*play.GetPlayPoolResp, error) {
	return l.svcCtx.PlayRpc.GetPlayPool(l.ctx, req)
}

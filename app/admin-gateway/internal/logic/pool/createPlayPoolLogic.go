// Code scaffolded by goctl. Safe to edit.
package pool

import (
	"context"

	"gacha_srv/app/admin-gateway/internal/svc"
	"gacha_srv/app/play/play"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreatePlayPoolLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreatePlayPoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePlayPoolLogic {
	return &CreatePlayPoolLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// CreatePlayPool 创建统一玩赏池草稿（幂等键由 handler 注入请求体）。
func (l *CreatePlayPoolLogic) CreatePlayPool(req *play.CreatePlayPoolReq) (*play.CreatePlayPoolResp, error) {
	return l.svcCtx.PlayRpc.CreatePlayPool(l.ctx, req)
}

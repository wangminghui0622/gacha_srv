package gameimpl

import (
	"context"

	"gacha_srv/app/play/internal/playpool"
	"gacha_srv/app/play/internal/svc"
	"gacha_srv/app/play/play"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ListPlayPoolHistory 查询赏池修改历史（最新在前）。
func ListPlayPoolHistory(ctx context.Context, svcCtx *svc.ServiceContext, in *play.ListPlayPoolHistoryReq) (*play.ListPlayPoolHistoryResp, error) {
	if in.PoolId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "poolId 非法")
	}
	rows, err := playpool.ListHistory(svcCtx.DB.WithContext(ctx), in.PoolId, int(in.Limit))
	if err != nil {
		return nil, err
	}
	items := make([]*play.PlayPoolHistoryItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, &play.PlayPoolHistoryItem{
			Id:         row.ID,
			Action:     row.Action,
			Reason:     row.Reason,
			OperatorId: row.OperatorID,
			CreatedAt:  row.CreatedAt.Unix(),
			BeforeJson: row.BeforeJSON,
			AfterJson:  row.AfterJSON,
		})
	}
	return &play.ListPlayPoolHistoryResp{Items: items}, nil
}

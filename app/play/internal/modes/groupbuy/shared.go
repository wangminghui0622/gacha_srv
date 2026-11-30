package groupbuy

import (
	"context"

	"gacha_srv/app/marketing/marketingClient"
	"gacha_srv/app/play/internal/core"
	"gacha_srv/app/play/internal/playkit"
	"gacha_srv/app/play/internal/svc"
	"gacha_srv/app/play/play"
	"gacha_srv/pkg/utils"
)

const (
	prizeCash   int64 = playkit.KindCash
	prizePoints int64 = playkit.KindPoints
	prizeCoupon int64 = playkit.KindCoupon
)

func isPrizeInt(v bool) int64 {
	if v {
		return 1
	}
	return 0
}

func couponNameOf(ctx context.Context, svcCtx *svc.ServiceContext, templateNo string) string {
	if templateNo == "" {
		return ""
	}
	tpl, err := svcCtx.MarketingRpc.GetCouponTemplateByNo(ctx, &marketingClient.GetCouponTemplateByNoReq{TemplateNo: templateNo})
	if err != nil {
		return ""
	}
	return tpl.GetName()
}

func prizeShapeItem(ctx context.Context, svcCtx *svc.ServiceContext, shape core.PrizeShape) *play.PrizeItem {
	item := &play.PrizeItem{
		Kind:             shape.PrizeKind,
		Points:           shape.PointsAmount,
		CouponTemplateNo: shape.CouponTemplateNo,
		SkuId:            shape.SkuId,
		ItemName:         shape.ItemName,
	}
	switch shape.PrizeKind {
	case prizeCash:
		item.Amount = utils.FenToYuan(shape.CashFen)
	case prizeCoupon:
		item.CouponName = couponNameOf(ctx, svcCtx, shape.CouponTemplateNo)
	}
	return item
}

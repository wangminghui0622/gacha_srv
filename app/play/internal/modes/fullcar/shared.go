package fullcar

import (
	"context"

	"gacha_srv/app/marketing/marketingClient"
	"gacha_srv/app/play/internal/playkit"
	"gacha_srv/app/play/internal/svc"
)

const (
	prizeCash   int64 = playkit.KindCash
	prizePoints int64 = playkit.KindPoints
	prizeCoupon int64 = playkit.KindCoupon
	prizeGoods  int64 = playkit.KindGoods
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

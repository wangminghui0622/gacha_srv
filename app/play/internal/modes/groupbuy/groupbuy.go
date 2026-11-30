// Package groupbuy 负责拼团赏自己的配置校验和发布投影。
package groupbuy

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"gacha_srv/app/play/play"
	gamemodel "gacha_srv/pkg/model/gacha_play"
	gamemodelnc "gacha_srv/pkg/model_nocache/gacha_play"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const prizeGoods int64 = 5

type poolConfig struct {
	TargetBetCount   int64 `json:"targetBetCount"`
	PerBetAwardLimit int64 `json:"perBetAwardLimit"`
}

func parsePoolConfig(raw string) (poolConfig, error) {
	var c poolConfig
	if err := json.Unmarshal([]byte(jsonOrDefault(raw)), &c); err != nil {
		return c, err
	}
	if c.TargetBetCount < 2 || c.TargetBetCount > 1000 {
		return c, fmt.Errorf("targetBetCount 必须在 2..1000")
	}
	if c.PerBetAwardLimit < 0 {
		return c, fmt.Errorf("perBetAwardLimit 不能为负")
	}
	return c, nil
}

// Validate 校验拼团赏配置。
func Validate(in *play.CreatePlayPoolDraftReq) error {
	if _, err := parsePoolConfig(in.ConfigJson); err != nil {
		return abortf("拼团 configJson 非法: %v", err)
	}
	luckyIndexes := map[int64]bool{}
	for _, p := range in.Prizes {
		if p.SpecialKind == "LUCKY" {
			if p.Quantity < 0 {
				return abortf("幸运奖 %s 必须配置有限数量", p.Name)
			}
			if p.PrizeType == 2 {
				if p.CashFen > 0 || p.PointsAmount > 0 || p.CouponTemplateNo != "" {
					return abortf("幸运实物奖 %s 不能同时配置现金/积分/券", p.Name)
				}
			} else if p.CashFen <= 0 && p.PointsAmount <= 0 && p.CouponTemplateNo == "" {
				return abortf("幸运奖 %s 缺少奖金配置", p.Name)
			}
			luckyIndexes[p.PrizeIndex] = true
		}
	}
	if len(luckyIndexes) == 0 {
		return abortf("拼团至少需要一个 LUCKY 幸运奖")
	}
	ordinary := map[int64]bool{}
	for _, p := range in.Prizes {
		if p.SpecialKind == "" && !p.HasParent {
			ordinary[p.PrizeIndex] = true
		}
	}
	if len(ordinary) == 0 {
		return abortf("拼团至少需要一个普通条目")
	}
	for _, p := range in.Prizes {
		switch p.SpecialKind {
		case "":
			if p.HasParent {
				if !ordinary[p.ParentIndex] {
					return abortf("拼团子奖 %s 指向的父条目不存在", p.Name)
				}
				if p.PrizeType == 2 {
					if p.CashFen > 0 || p.PointsAmount > 0 || p.CouponTemplateNo != "" {
						return abortf("拼团实物子奖 %s 不能同时配置现金/积分/券", p.Name)
					}
				} else if p.CashFen <= 0 && p.PointsAmount <= 0 && p.CouponTemplateNo == "" {
					return abortf("拼团子奖 %s 缺少奖金配置", p.Name)
				}
			}
		case "LUCKY":
			if p.HasParent {
				return abortf("奖品 %s 只有普通子奖才能引用父奖", p.Name)
			}
		case "LUCKY_CHILD":
			if !luckyIndexes[p.TargetValue] {
				return abortf("幸运子奖 %s 指向的幸运奖不存在", p.Name)
			}
			if p.PrizeType == 2 {
				if p.CashFen > 0 || p.PointsAmount > 0 || p.CouponTemplateNo != "" {
					return abortf("幸运实物子奖 %s 不能同时配置现金/积分/券", p.Name)
				}
			} else if p.CashFen <= 0 && p.PointsAmount <= 0 && p.CouponTemplateNo == "" {
				return abortf("幸运子奖 %s 缺少奖金配置", p.Name)
			}
		default:
			return abortf("拼团不支持 specialKind=%s", p.SpecialKind)
		}
	}
	return nil
}

// Materialize 把当前配置投影到拼团运行表。
func Materialize(db *gorm.DB, v *gamemodelnc.PlayPoolVersion, prizes []gamemodelnc.PlayPoolPrize) error {
	cfg, err := parsePoolConfig(v.ConfigJson)
	if err != nil {
		return status.Error(codes.InvalidArgument, "拼团 configJson 非法: "+err.Error())
	}
	type luckyJSON struct {
		PrizeIndex       int64  `json:"prize_index"`
		PrizeKind        int64  `json:"prize_kind"`
		CashFen          int64  `json:"cash_fen"`
		PointsAmount     int64  `json:"points_amount"`
		CouponTemplateNo string `json:"coupon_template_no"`
		SkuId            int64  `json:"sku_id,omitempty"`
		ItemName         string `json:"item_name,omitempty"`
		Quantity         int32  `json:"quantity"`
	}
	type luckyChildJSON struct {
		LuckyIndex       int64  `json:"lucky_index"`
		PrizeKind        int64  `json:"prize_kind"`
		CashFen          int64  `json:"cash_fen"`
		PointsAmount     int64  `json:"points_amount"`
		CouponTemplateNo string `json:"coupon_template_no"`
		SkuId            int64  `json:"sku_id,omitempty"`
		ItemName         string `json:"item_name,omitempty"`
		Quantity         int32  `json:"quantity"`
	}

	luckyOrdinal := map[int32]int32{}
	lucky := make([]luckyJSON, 0)
	children := make([]luckyChildJSON, 0)
	for _, p := range prizes {
		if p.SpecialKind == "LUCKY" {
			kind := assetKind(&p)
			if p.PrizeType == 2 {
				kind = prizeGoods
			}
			luckyOrdinal[p.PrizeIndex] = int32(len(lucky))
			lucky = append(lucky, luckyJSON{
				PrizeIndex:       int64(len(lucky)),
				PrizeKind:        kind,
				CashFen:          p.CashFen,
				PointsAmount:     p.PointsAmount,
				CouponTemplateNo: p.CouponTemplateNo,
				SkuId:            p.SkuId,
				ItemName:         p.Name,
				Quantity:         p.Quantity,
			})
		}
	}
	for _, p := range prizes {
		if p.SpecialKind != "LUCKY_CHILD" {
			continue
		}
		ordinal, ok := luckyOrdinal[int32(p.TargetValue)]
		if !ok {
			return status.Error(codes.InvalidArgument, fmt.Sprintf("幸运子奖 %s 指向的幸运奖不存在", p.Name))
		}
		children = append(children, luckyChildJSON{
			LuckyIndex:       int64(ordinal),
			PrizeKind:        prizeKind(&p),
			CashFen:          p.CashFen,
			PointsAmount:     p.PointsAmount,
			CouponTemplateNo: p.CouponTemplateNo,
			SkuId:            p.SkuId,
			ItemName:         p.Name,
			Quantity:         p.Quantity,
		})
	}
	luckyJSONBytes, err := json.Marshal(lucky)
	if err != nil {
		return err
	}
	childrenJSONBytes, err := json.Marshal(children)
	if err != nil {
		return err
	}

	now := time.Now()
	if err := upsertConfig(db, &gamemodel.GroupBuyConfigs{
		Id:                v.PoolId,
		Name:              v.Name,
		PriceFen:          v.PriceFen,
		TargetBetCount:    cfg.TargetBetCount,
		PerBetAwardLimit:  cfg.PerBetAwardLimit,
		LuckyPrizesJson:   string(luckyJSONBytes),
		LuckyChildrenJson: string(childrenJSONBytes),
		Status:            1,
		CreatedAt:         now,
		UpdatedAt:         now,
	}, []string{"name", "price_fen", "target_bet_count", "per_bet_award_limit", "lucky_prizes_json", "lucky_children_json", "status", "updated_at"}); err != nil {
		return err
	}
	if err := db.Where("config_id = ?", v.PoolId).Delete(&gamemodel.GroupBuyEntries{}).Error; err != nil {
		return err
	}

	parentIDs := map[int32]int64{}
	for i := range prizes {
		p := &prizes[i]
		if p.SpecialKind != "" || p.ParentIndex >= 0 {
			continue
		}
		row := &gamemodel.GroupBuyEntries{
			ConfigId:  v.PoolId,
			Name:      p.Name,
			Weight:    p.Weight,
			Quantity:  int64(p.Quantity),
			Remaining: int64(p.Remaining),
			IsPrize:   int64(p.IsPrize),
			PrizeKind: normalPrizeKind(p),
			SkuId:     p.SkuId,
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := db.Create(row).Error; err != nil {
			return err
		}
		parentIDs[p.PrizeIndex] = row.Id
	}
	for i := range prizes {
		p := &prizes[i]
		if p.SpecialKind != "" || p.ParentIndex < 0 {
			continue
		}
		parentID, ok := parentIDs[p.ParentIndex]
		if !ok {
			return status.Error(codes.InvalidArgument, fmt.Sprintf("拼团子奖 %s 指向的父条目不存在", p.Name))
		}
		if err := db.Create(&gamemodel.GroupBuyEntries{
			ConfigId:         v.PoolId,
			Name:             p.Name,
			Weight:           0,
			Quantity:         int64(p.Quantity),
			Remaining:        int64(p.Remaining),
			IsPrize:          int64(p.IsPrize),
			ParentEntryId:    parentID,
			PrizeKind:        prizeKind(p),
			CashFen:          p.CashFen,
			PointsAmount:     p.PointsAmount,
			CouponTemplateNo: p.CouponTemplateNo,
			SkuId:            p.SkuId,
			CreatedAt:        now,
			UpdatedAt:        now,
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

func jsonOrDefault(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return "{}"
	}
	return raw
}

func abortf(format string, args ...interface{}) error {
	return status.Error(codes.InvalidArgument, fmt.Sprintf(format, args...))
}

func normalPrizeKind(p *gamemodelnc.PlayPoolPrize) int64 {
	if p.PrizeType == 2 {
		return prizeGoods
	}
	return 0
}

func prizeKind(p *gamemodelnc.PlayPoolPrize) int64 {
	if p.PrizeType == 2 {
		return prizeGoods
	}
	return assetKind(p)
}

func assetKind(p *gamemodelnc.PlayPoolPrize) int64 {
	switch {
	case p.CashFen > 0:
		return 1
	case p.PointsAmount > 0:
		return 2
	case p.CouponTemplateNo != "":
		return 3
	default:
		return 0
	}
}

func upsertConfig(db *gorm.DB, row interface{}, columns []string) error {
	return db.Clauses(clause.OnConflict{DoUpdates: clause.AssignmentColumns(columns)}).Create(row).Error
}

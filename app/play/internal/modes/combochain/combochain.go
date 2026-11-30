// Package combochain 负责串串赏自己的配置校验和发布投影。
package combochain

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"gacha_srv/app/play/internal/core"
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
	TicketsPerCar             int64 `json:"ticketsPerCar"`
	TotalCars                 int64 `json:"totalCars"`
	TierTriggerProbabilityBps int64 `json:"tierTriggerProbabilityBps"`
}

func parsePoolConfig(raw string) (poolConfig, error) {
	var c poolConfig
	if err := json.Unmarshal([]byte(jsonOrDefault(raw)), &c); err != nil {
		return c, err
	}
	if c.TicketsPerCar < 2 || c.TicketsPerCar > 1000 {
		return c, fmt.Errorf("ticketsPerCar 必须在 2..1000")
	}
	if c.TotalCars < 1 || c.TotalCars > 10000 {
		return c, fmt.Errorf("totalCars 必须在 1..10000")
	}
	if c.TierTriggerProbabilityBps < 0 || c.TierTriggerProbabilityBps > 10000 {
		return c, fmt.Errorf("tierTriggerProbabilityBps 必须在 0..10000")
	}
	return c, nil
}

// Validate 校验串串赏配置。
func Validate(in *play.CreatePlayPoolDraftReq) error {
	if _, err := parsePoolConfig(in.ConfigJson); err != nil {
		return abortf("连击链 configJson 非法: %v", err)
	}
	globals := 0
	for _, p := range in.Prizes {
		switch p.SpecialKind {
		case "GLOBAL":
			if p.TargetValue < 0 {
				return abortf("全局奖 %s 的 targetValue(槽位) 不能为负", p.Name)
			}
			if p.PrizeType == 2 {
				if p.CashFen > 0 || p.PointsAmount > 0 || p.CouponTemplateNo != "" {
					return abortf("全局实物奖 %s 不能同时配置现金/积分/券", p.Name)
				}
			} else if p.CashFen <= 0 && p.PointsAmount <= 0 && p.CouponTemplateNo == "" {
				return abortf("全局奖 %s 缺少奖金配置", p.Name)
			}
			globals++
		case "COMBO_TIER", "EMPTY_STREAK", "WIN_STREAK":
			if p.PrizeType == 2 {
				if p.CashFen > 0 || p.PointsAmount > 0 || p.CouponTemplateNo != "" {
					return abortf("共享实物奖 %s 不能同时配置现金/积分/券", p.Name)
				}
			} else if p.CashFen <= 0 && p.PointsAmount <= 0 && p.CouponTemplateNo == "" {
				return abortf("共享奖 %s 缺少奖金配置", p.Name)
			}
			if p.Quantity < 0 {
				return abortf("共享奖 %s 必须配置有限数量", p.Name)
			}
			if p.ExtraJson != "" {
				var extra struct {
					TierWeight           int32 `json:"tierWeight"`
					ConcentrateThreshold int32 `json:"concentrateThreshold"`
					StreakThreshold      int32 `json:"streakThreshold"`
				}
				if err := json.Unmarshal([]byte(p.ExtraJson), &extra); err != nil {
					return abortf("共享奖 %s 的 extraJson 非法: %v", p.Name, err)
				}
			}
		default:
			return abortf("连击链不支持 specialKind=%s", p.SpecialKind)
		}
	}
	if globals == 0 {
		return abortf("连击链至少需要一个 GLOBAL 全局奖")
	}
	return nil
}

// Materialize 把当前配置投影到串串赏运行表。
func Materialize(db *gorm.DB, v *gamemodelnc.PlayPoolVersion, prizes []gamemodelnc.PlayPoolPrize) error {
	cfg, err := parsePoolConfig(v.ConfigJson)
	if err != nil {
		return status.Error(codes.InvalidArgument, "连击链 configJson 非法: "+err.Error())
	}
	globals := make([]core.ComboChainGlobalSlot, 0)
	shared := make([]core.ComboChainSharedPrize, 0)
	for _, p := range prizes {
		kind := prizeKind(&p)
		itemName := ""
		if kind == prizeGoods {
			itemName = p.Name
		}
		shape := core.PrizeShape{
			PrizeKind:        kind,
			CashFen:          p.CashFen,
			PointsAmount:     p.PointsAmount,
			CouponTemplateNo: p.CouponTemplateNo,
			SkuId:            p.SkuId,
			ItemName:         itemName,
		}
		switch p.SpecialKind {
		case "GLOBAL":
			globals = append(globals, core.ComboChainGlobalSlot{Index: int(p.TargetValue), PrizeShape: shape})
		case "COMBO_TIER", "EMPTY_STREAK", "WIN_STREAK":
			extra := struct {
				TierWeight           int32 `json:"tierWeight"`
				ConcentrateThreshold int32 `json:"concentrateThreshold"`
				StreakThreshold      int32 `json:"streakThreshold"`
			}{}
			if strings.TrimSpace(p.ExtraJson) != "" {
				if err := json.Unmarshal([]byte(p.ExtraJson), &extra); err != nil {
					return status.Error(codes.InvalidArgument, fmt.Sprintf("共享奖 %s 的 extraJson 非法: %v", p.Name, err))
				}
			}
			shared = append(shared, core.ComboChainSharedPrize{
				Kind:                 p.SpecialKind,
				Quantity:             p.Quantity,
				TierWeight:           extra.TierWeight,
				ConcentrateThreshold: extra.ConcentrateThreshold,
				StreakThreshold:      extra.StreakThreshold,
				PrizeShape:           shape,
			})
		default:
			return status.Error(codes.InvalidArgument, fmt.Sprintf("连击链奖品 %s 类别非法", p.Name))
		}
	}
	globalJSON, err := json.Marshal(globals)
	if err != nil {
		return err
	}
	sharedJSON, err := json.Marshal(shared)
	if err != nil {
		return err
	}
	now := time.Now()
	return upsertConfig(db, &gamemodel.ComboChainConfigs{
		Id:                        v.PoolId,
		Name:                      v.Name,
		PriceFen:                  v.PriceFen,
		TicketsPerCar:             cfg.TicketsPerCar,
		TotalCars:                 cfg.TotalCars,
		GlobalSlotsJson:           string(globalJSON),
		SharedPrizesJson:          string(sharedJSON),
		TierTriggerProbabilityBps: cfg.TierTriggerProbabilityBps,
		Status:                    1,
		CreatedAt:                 now,
		UpdatedAt:                 now,
	}, []string{"name", "price_fen", "tickets_per_car", "total_cars", "global_slots_json", "shared_prizes_json", "tier_trigger_probability_bps", "status", "updated_at"})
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

func prizeKind(p *gamemodelnc.PlayPoolPrize) int64 {
	if p.PrizeType == 2 {
		return prizeGoods
	}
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

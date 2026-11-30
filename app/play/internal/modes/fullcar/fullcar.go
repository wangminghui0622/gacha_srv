// Package fullcar 负责满车赏自己的配置校验和发布投影。
package fullcar

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"gacha_srv/app/play/internal/core"
	"gacha_srv/app/play/internal/playpool"
	"gacha_srv/app/play/play"
	gamemodel "gacha_srv/pkg/model/gacha_play"
	gamemodelnc "gacha_srv/pkg/model_nocache/gacha_play"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type poolConfig struct {
	SeatCount int64 `json:"seatCount"`
}

func parsePoolConfig(raw string) (poolConfig, error) {
	var c poolConfig
	if err := json.Unmarshal([]byte(jsonOrDefault(raw)), &c); err != nil {
		return c, err
	}
	if c.SeatCount < 2 || c.SeatCount > 1000 {
		return c, fmt.Errorf("seatCount 必须在 2..1000")
	}
	return c, nil
}

// Validate 校验满车赏配置。
func Validate(in *play.CreatePlayPoolReq) error {
	if _, err := parsePoolConfig(in.ConfigJson); err != nil {
		return abortf("整车 configJson 非法: %v", err)
	}
	settlements, entries := 0, 0
	for _, p := range in.Prizes {
		switch p.SpecialKind {
		case "":
			entries++
			if p.PrizeType == 2 && (p.CashFen > 0 || p.PointsAmount > 0 || p.CouponTemplateNo != "") {
				return abortf("整车实物条目 %s 不能同时配置现金/积分/券", p.Name)
			}
		case "SETTLEMENT":
			if p.PrizeType == 2 {
				return abortf("整车结算奖 %s 暂不支持实物 SKU", p.Name)
			}
			if p.TargetValue != 1 && p.TargetValue != 2 {
				return abortf("整车结算奖 %s 的 targetValue 必须是 1(幸运) 或 2(普通)", p.Name)
			}
			if p.Weight <= 0 {
				return abortf("整车结算奖 %s 权重必须大于 0", p.Name)
			}
			if p.CashFen <= 0 && p.PointsAmount <= 0 && p.CouponTemplateNo == "" {
				return abortf("整车结算奖 %s 缺少奖金配置", p.Name)
			}
			settlements++
		default:
			return abortf("整车不支持 specialKind=%s", p.SpecialKind)
		}
	}
	if entries == 0 {
		return abortf("整车至少需要一个普通条目")
	}
	if settlements == 0 {
		return abortf("整车至少需要一个 SETTLEMENT 结算奖")
	}
	return nil
}

// Materialize 把当前配置投影到满车运行表。
func Materialize(db *gorm.DB, pool *playpool.Pool) error {
	prizes := pool.Prizes
	cfg, err := parsePoolConfig(pool.ConfigJSON)
	if err != nil {
		return status.Error(codes.InvalidArgument, "整车 configJson 非法: "+err.Error())
	}
	settlements := make([]core.FullCarSettlementPrize, 0)
	entries := make([]gamemodel.FullCarEntries, 0)
	for _, p := range prizes {
		if p.SpecialKind == "SETTLEMENT" {
			if p.PrizeType == 2 {
				return status.Error(codes.InvalidArgument, fmt.Sprintf("整车结算奖 %s 暂不支持实物 SKU", p.Name))
			}
			settlements = append(settlements, core.FullCarSettlementPrize{
				Tier:             int32(p.TargetValue),
				Weight:           uint64(p.Weight),
				PrizeKind:        assetKind(p),
				CashFen:          p.CashFen,
				PointsAmount:     p.PointsAmount,
				CouponTemplateNo: p.CouponTemplateNo,
			})
			continue
		}
		entries = append(entries, gamemodel.FullCarEntries{
			ConfigId:  pool.ID,
			Name:      p.Name,
			Weight:    p.Weight,
			Quantity:  int64(p.Quantity),
			Remaining: int64(p.Quantity),
			IsPrize:   isPrizeInt(p.IsPrize),
			SkuId:     p.SkuID,
		})
	}
	settlementJSON, err := json.Marshal(settlements)
	if err != nil {
		return err
	}
	now := time.Now()
	if err := upsertConfig(db, &gamemodel.FullCarConfigs{
		Id:                   pool.ID,
		Name:                 pool.Name,
		PriceFen:             pool.PriceFen,
		SeatCount:            cfg.SeatCount,
		SettlementPrizesJson: string(settlementJSON),
		Status:               1,
		CreatedAt:            now,
		UpdatedAt:            now,
	}, []string{"name", "price_fen", "seat_count", "settlement_prizes_json", "status", "updated_at"}); err != nil {
		return err
	}
	if err := db.Where("config_id = ?", pool.ID).Delete(&gamemodel.FullCarEntries{}).Error; err != nil {
		return err
	}
	if len(entries) == 0 {
		return status.Error(codes.InvalidArgument, "整车没有普通条目")
	}
	if err := db.Create(&entries).Error; err != nil {
		return err
	}
	return db.Create(&gamemodelnc.FullCarState{
		ConfigId:         pool.ID,
		SeatsJson:        marshalSeats(make([]int64, cfg.SeatCount)),
		AwardsJson:       "[]",
		RemainingTickets: cfg.SeatCount,
		Status:           1,
		CreatedAt:        now,
		UpdatedAt:        now,
	}).Error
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

func assetKind(p *playpool.Prize) int64 {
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

func marshalSeats(seats []int64) string {
	b, _ := json.Marshal(seats)
	return string(b)
}

func upsertConfig(db *gorm.DB, row interface{}, columns []string) error {
	return db.Clauses(clause.OnConflict{DoUpdates: clause.AssignmentColumns(columns)}).Create(row).Error
}

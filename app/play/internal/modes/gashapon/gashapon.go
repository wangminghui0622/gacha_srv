// Package gashapon 负责吉祥赏（扭蛋）自己的配置校验和发布投影。
package gashapon

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gacha_srv/app/play/internal/playpool"
	"gacha_srv/app/play/play"
	gamemodel "gacha_srv/pkg/model/gacha_play"
	gamemodelnc "gacha_srv/pkg/model_nocache/gacha_play"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const prizeGoods int64 = 5

// Validate 校验吉祥赏配置。
func Validate(in *play.CreatePlayPoolReq) error {
	specials := 0
	for _, p := range in.Prizes {
		if p.SpecialKind == "" {
			if p.Quantity < 0 {
				return abortf("扭蛋普通赏 %s 必须限量", p.Name)
			}
			if p.PrizeType == 2 && (p.CashFen > 0 || p.PointsAmount > 0 || p.CouponTemplateNo != "") {
				return abortf("扭蛋实物赏 %s 不能同时配置现金/积分/券", p.Name)
			}
			continue
		}
		switch p.SpecialKind {
		case "LAST", "MVP", "LUCKY":
		default:
			return abortf("扭蛋不支持 specialKind=%s", p.SpecialKind)
		}
		if p.PrizeType == 2 {
			if p.CashFen > 0 || p.PointsAmount > 0 || p.CouponTemplateNo != "" {
				return abortf("扭蛋实物特别赏 %s 不能同时配置现金/积分/券", p.Name)
			}
		} else if p.CashFen <= 0 && p.PointsAmount <= 0 && p.CouponTemplateNo == "" {
			return abortf("特别赏 %s 缺少奖金配置", p.Name)
		}
		specials++
	}
	if specials == 0 {
		return abortf("扭蛋必须配置至少一个特别赏")
	}
	return nil
}

// Materialize 把当前配置投影到吉祥赏运行表。
func Materialize(db *gorm.DB, pool *playpool.Pool) error {
	prizes := pool.Prizes
	type specialPrize struct {
		PrizeIndex       int32  `json:"prize_index"`
		SpecialKind      string `json:"special_kind"`
		PrizeKind        int64  `json:"prize_kind"`
		CashFen          int64  `json:"cash_fen"`
		PointsAmount     int64  `json:"points_amount"`
		CouponTemplateNo string `json:"coupon_template_no"`
		SkuId            int64  `json:"sku_id,omitempty"`
		ItemName         string `json:"item_name,omitempty"`
		Name             string `json:"name,omitempty"`
		PrizeGrade       string `json:"prize_grade,omitempty"`
		ImageUrl         string `json:"image_url,omitempty"`
		Quantity         int32  `json:"quantity"`
		StageOrder       int32  `json:"stage_order"`
	}
	specials := make([]specialPrize, 0)
	entries := make([]gamemodel.GashaponEntries, 0)
	for _, p := range prizes {
		if p.SpecialKind != "" {
			kind := prizeKind(p)
			if kind == 0 {
				return status.Error(codes.InvalidArgument, fmt.Sprintf("特别赏 %s 缺少奖金配置", p.Name))
			}
			itemName := ""
			if kind == prizeGoods {
				itemName = p.Name
			}
			stage := int32(0)
			if p.SpecialKind == "LUCKY" && p.TargetValue > 0 {
				stage = int32(p.TargetValue)
			}
			specials = append(specials, specialPrize{
				PrizeIndex:       int32(len(specials)),
				SpecialKind:      p.SpecialKind,
				PrizeKind:        kind,
				CashFen:          p.CashFen,
				PointsAmount:     p.PointsAmount,
				CouponTemplateNo: p.CouponTemplateNo,
				SkuId:            p.SkuID,
				ItemName:         itemName,
				Name:             p.Name,
				PrizeGrade:       p.PrizeGrade,
				ImageUrl:         p.ImageURL,
				Quantity:         int32(p.Quantity),
				StageOrder:       stage,
			})
			continue
		}
		entries = append(entries, gamemodel.GashaponEntries{
			ConfigId:  pool.ID,
			Name:      p.Name,
			Weight:    p.Weight,
			Quantity:  int64(p.Quantity),
			Remaining: int64(p.Quantity),
			IsPrize:   isPrizeInt(p.IsPrize),
			SkuId:     p.SkuID,
		})
	}
	specialJSON, err := json.Marshal(specials)
	if err != nil {
		return err
	}
	now := time.Now()
	if err := upsertConfig(db, &gamemodel.GashaponConfigs{
		Id:                pool.ID,
		Name:              pool.Name,
		PriceFen:          pool.PriceFen,
		SpecialPrizesJson: string(specialJSON),
		Status:            1,
		CreatedAt:         now,
		UpdatedAt:         now,
	}, []string{"name", "price_fen", "special_prizes_json", "status", "updated_at"}); err != nil {
		return err
	}
	if err := db.Where("config_id = ?", pool.ID).Delete(&gamemodel.GashaponEntries{}).Error; err != nil {
		return err
	}
	if len(entries) == 0 {
		return status.Error(codes.InvalidArgument, "扭蛋没有普通赏")
	}
	if err := db.Create(&entries).Error; err != nil {
		return err
	}

	var st gamemodelnc.GashaponState
	err = db.Where("config_id = ?", pool.ID).First(&st).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		var total int64
		for _, e := range entries {
			if e.Quantity < 0 {
				return status.Error(codes.InvalidArgument, fmt.Sprintf("扭蛋条目 %s 必须限量", e.Name))
			}
			total += e.Quantity
		}
		if total <= 0 {
			return status.Error(codes.InvalidArgument, "扭蛋总票数必须大于 0")
		}
		return db.Create(&gamemodelnc.GashaponState{
			ConfigId:         pool.ID,
			ParticipantsJson: "{}",
			RecordsJson:      "[]",
			SentJson:         sentJSON(make([]int32, len(specials))),
			AwardsJson:       "[]",
			RemainingTickets: total,
			Status:           1,
			CreatedAt:        now,
			UpdatedAt:        now,
		}).Error
	}
	return err
}

func abortf(format string, args ...interface{}) error {
	return status.Error(codes.InvalidArgument, fmt.Sprintf(format, args...))
}

func prizeKind(p *playpool.Prize) int64 {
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

func sentJSON(sent []int32) string {
	b, _ := json.Marshal(sent)
	return string(b)
}

func upsertConfig(db *gorm.DB, row interface{}, columns []string) error {
	return db.Clauses(clause.OnConflict{DoUpdates: clause.AssignmentColumns(columns)}).Create(row).Error
}

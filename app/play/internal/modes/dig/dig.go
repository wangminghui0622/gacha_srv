// Package dig 负责挖宝赏自己的配置校验和发布投影。
package dig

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
	CellCount int64 `json:"cellCount"`
}

func parsePoolConfig(raw string) (poolConfig, error) {
	var c poolConfig
	if err := json.Unmarshal([]byte(jsonOrDefault(raw)), &c); err != nil {
		return c, err
	}
	if c.CellCount < 1 || c.CellCount > 62 {
		return c, fmt.Errorf("cellCount 必须在 1..62")
	}
	return c, nil
}

// Validate 校验挖宝赏配置。
func Validate(in *play.CreatePlayPoolDraftReq) error {
	cfg, err := parsePoolConfig(in.ConfigJson)
	if err != nil {
		return abortf("挖宝 configJson 非法: %v", err)
	}
	cells := map[int64]bool{}
	for _, p := range in.Prizes {
		if p.SpecialKind != "" {
			return abortf("挖宝不支持 specialKind=%s", p.SpecialKind)
		}
		if p.TargetValue < 0 || p.TargetValue >= cfg.CellCount {
			return abortf("挖宝格 %s 的 targetValue 必须在 0..%d", p.Name, cfg.CellCount-1)
		}
		if cells[p.TargetValue] {
			return abortf("挖宝格 targetValue 重复: %d", p.TargetValue)
		}
		cells[p.TargetValue] = true
		if p.PrizeType == 2 && (p.CashFen > 0 || p.PointsAmount > 0 || p.CouponTemplateNo != "") {
			return abortf("挖宝实物格 %s 不能同时配置现金/积分/券", p.Name)
		}
	}
	return nil
}

// Materialize 把当前配置投影到挖宝运行表。
func Materialize(db *gorm.DB, v *gamemodelnc.PlayPoolVersion, prizes []gamemodelnc.PlayPoolPrize) error {
	cfg, err := parsePoolConfig(v.ConfigJson)
	if err != nil {
		return status.Error(codes.InvalidArgument, "挖宝 configJson 非法: "+err.Error())
	}
	cells := make([]gamemodel.DigBoxCells, 0, len(prizes))
	for _, p := range prizes {
		kind := assetKind(&p)
		if p.PrizeType == 2 {
			kind = prizeGoods
		}
		cells = append(cells, gamemodel.DigBoxCells{
			ConfigId:         v.PoolId,
			CellIndex:        int64(p.TargetValue),
			PrizeKind:        kind,
			CashFen:          p.CashFen,
			PointsAmount:     p.PointsAmount,
			CouponTemplateNo: p.CouponTemplateNo,
			SkuId:            p.SkuId,
			ItemName:         p.Name,
		})
	}
	now := time.Now()
	if err := upsertConfig(db, &gamemodel.DigBoxConfigs{
		Id:        v.PoolId,
		Name:      v.Name,
		PriceFen:  v.PriceFen,
		CellCount: cfg.CellCount,
		Status:    1,
		CreatedAt: now,
		UpdatedAt: now,
	}, []string{"name", "price_fen", "cell_count", "status", "updated_at"}); err != nil {
		return err
	}
	if err := db.Where("config_id = ?", v.PoolId).Delete(&gamemodel.DigBoxCells{}).Error; err != nil {
		return err
	}
	if len(cells) == 0 {
		return status.Error(codes.InvalidArgument, "挖宝没有格子")
	}
	return db.Create(&cells).Error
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

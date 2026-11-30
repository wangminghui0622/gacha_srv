package gameimpl

import (
	"fmt"

	modeComboChain "gacha_srv/app/play/internal/modes/combochain"
	modeDig "gacha_srv/app/play/internal/modes/dig"
	modeFullCar "gacha_srv/app/play/internal/modes/fullcar"
	modeGashapon "gacha_srv/app/play/internal/modes/gashapon"
	modeGroupBuy "gacha_srv/app/play/internal/modes/groupbuy"
	modeMemoryMatch "gacha_srv/app/play/internal/modes/memorymatch"
	gamemodelnc "gacha_srv/pkg/model_nocache/gacha_play"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

// ══════════════ 统一玩赏池：发布投影 ═══════════════
//
// 统一表 play_pool_* 是配置的单一事实源；发布时按 mode 投影到各玩法
// 现有运行表（config + entries/cells），玩法运行态无需改动。
//
// config_json（camelCase）约定：
//   gashapon     {}
//   fullcar      {"seatCount":4}
//   combochain   {"ticketsPerCar":2,"totalCars":10,"tierTriggerProbabilityBps":300}
//   dig          {"cellCount":9}
//   groupbuy     {"targetBetCount":3,"perBetAwardLimit":0}
//   memorymatch  {"roundsPerPurchase":3,"maxPairCount":3,...,"facePresets":[...],"backPresets":[...]}

func materializePlayPool(db *gorm.DB, v *gamemodelnc.PlayPoolVersion, prizes []gamemodelnc.PlayPoolPrize) error {
	for _, p := range prizes {
		if p.PrizeType == 3 {
			return status.Error(codes.InvalidArgument, fmt.Sprintf("奖品 %s 使用箱子类型，玩法投影暂不支持", p.Name))
		}
	}
	// 新版本发布重置运行态（entries 库存已替换；旧 state 会与之不一致）。
	// 历史 records 保留；管理端应在无进行中购买时发布新版本。
	if err := resetPlayRuntimeState(db, v.Mode, v.PoolId); err != nil {
		return err
	}
	switch v.Mode {
	case "gashapon":
		return modeGashapon.Materialize(db, v, prizes)
	case "fullcar":
		return modeFullCar.Materialize(db, v, prizes)
	case "combochain":
		return modeComboChain.Materialize(db, v, prizes)
	case "dig":
		return modeDig.Materialize(db, v, prizes)
	case "groupbuy":
		return modeGroupBuy.Materialize(db, v, prizes)
	case "memorymatch":
		return modeMemoryMatch.Materialize(db, v, prizes)
	default:
		return status.Error(codes.InvalidArgument, "未知玩法")
	}
}

func resetPlayRuntimeState(db *gorm.DB, mode string, poolId int64) error {
	var err error
	switch mode {
	case "gashapon":
		err = db.Where("config_id = ?", poolId).Delete(&gamemodelnc.GashaponState{}).Error
		if err == nil {
			err = db.Where("config_id = ?", poolId).Delete(&gamemodelnc.GashaponLuckyAssignments{}).Error
		}
	case "fullcar":
		err = db.Where("config_id = ?", poolId).Delete(&gamemodelnc.FullCarState{}).Error
	case "groupbuy":
		err = db.Where("config_id = ?", poolId).Delete(&gamemodelnc.GroupBuyState{}).Error
	case "combochain":
		err = db.Where("config_id = ?", poolId).Delete(&gamemodelnc.ComboChainState{}).Error
	}
	return err
}

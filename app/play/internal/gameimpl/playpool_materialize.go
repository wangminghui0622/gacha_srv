package gameimpl

import (
	"fmt"

	"gacha_srv/app/play/internal/modes"
	"gacha_srv/app/play/internal/playpool"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

// ══════════════ 玩法池：发布投影 ═══════════════
//
// play_pool_catalog 是索引，play_<mode>_pools/prizes 是配置事实源；
// 发布时按 mode 调用对应玩法包的 Materialize 投影到运行表。
//
// config_json（camelCase）约定：
//   gashapon     {}
//   fullcar      {"seatCount":4}
//   combochain   {"ticketsPerCar":2,"totalCars":10,"tierTriggerProbabilityBps":300}
//   dig          {"cellCount":9}
//   groupbuy     {"targetBetCount":3,"perBetAwardLimit":0}
//   memorymatch  {"roundsPerPurchase":3,"maxPairCount":3,...,"facePresets":[...],"backPresets":[...]}

func materializePlayPool(db *gorm.DB, pool *playpool.Pool) error {
	for _, prize := range pool.Prizes {
		if prize.PrizeType == 3 {
			return status.Error(codes.InvalidArgument, fmt.Sprintf("奖品 %s 使用箱子类型，玩法投影暂不支持", prize.Name))
		}
	}
	ops, ok := modes.Runtime(pool.Mode)
	if !ok {
		return status.Error(codes.InvalidArgument, "未知玩法")
	}
	// 发布时重置运行态（entries 库存已替换；旧 state 会与之不一致）。
	// 历史 records 保留；管理端应在无进行中购买时发布。
	if err := ops.Reset(db, pool.ID); err != nil {
		return err
	}
	return ops.Materialize(db, pool)
}

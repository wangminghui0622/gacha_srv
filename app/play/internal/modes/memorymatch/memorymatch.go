// Package memorymatch 负责对对碰玩法自己的配置校验和发布投影。
// 统一池/接口只调用 Validate 和 Materialize，不关心内部字段。
package memorymatch

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"gacha_srv/app/play/internal/core/memorymatch"
	"gacha_srv/app/play/internal/repo"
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
	RoundsPerPurchase     int64           `json:"roundsPerPurchase"`
	MaxPairCount          int64           `json:"maxPairCount"`
	WalletKind            int64           `json:"walletKind"`
	SecondDestinyEnabled  int64           `json:"secondDestinyEnabled"`
	DeckStrategy          int64           `json:"deckStrategy"`
	PatternWeights        []int64         `json:"patternWeights"`
	ExactMinPairCount     int64           `json:"exactMinPairCount"`
	ExactMaxPairCount     int64           `json:"exactMaxPairCount"`
	ExactAttemptLimit     int64           `json:"exactAttemptLimit"`
	FacePresets           json.RawMessage `json:"facePresets"`
	BackPresets           json.RawMessage `json:"backPresets"`
	DefaultFacePresetId   int64           `json:"defaultFacePresetId"`
	DefaultBackPresetId   int64           `json:"defaultBackPresetId"`
	ChampionMinTotalPairs int64           `json:"championMinTotalPairs"`
	ChampionShareBps      int64           `json:"championShareBps"`

	FollowGlobal         *bool  `json:"followGlobal,omitempty"`
	InitialHandSize      *int64 `json:"initialHandSize,omitempty"`
	PairSize             *int64 `json:"pairSize,omitempty"`
	ReplenishCount       *int64 `json:"replenishCount,omitempty"`
	DestinyDoubleEnabled *int64 `json:"destinyDoubleEnabled,omitempty"`
	DestinyIncome        *int64 `json:"destinyIncome,omitempty"`
	DoubleDestinyBuff    *int64 `json:"doubleDestinyBuff,omitempty"`
	DestinyReplenishCost *int64 `json:"destinyReplenishCost,omitempty"`
	ResumeEnabled        *int64 `json:"resumeEnabled,omitempty"`
	HostModeEnabled      *int64 `json:"hostModeEnabled,omitempty"`
}

func jsonOrDefault(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return "{}"
	}
	return raw
}

func parsePoolConfig(raw string) (poolConfig, error) {
	var c poolConfig
	if err := json.Unmarshal([]byte(jsonOrDefault(raw)), &c); err != nil {
		return c, err
	}
	if c.WalletKind == 0 {
		c.WalletKind = 1
	}
	if c.DeckStrategy == 0 {
		c.DeckStrategy = 1
	}
	if c.ExactAttemptLimit == 0 {
		c.ExactAttemptLimit = 32
	}
	if c.DefaultFacePresetId == 0 {
		c.DefaultFacePresetId = 1
	}
	if c.DefaultBackPresetId == 0 {
		c.DefaultBackPresetId = 1
	}
	if c.RoundsPerPurchase < 1 || c.RoundsPerPurchase > 100 {
		return c, fmt.Errorf("roundsPerPurchase 必须在 1..100")
	}
	if c.MaxPairCount < 1 || c.MaxPairCount > 27 {
		return c, fmt.Errorf("maxPairCount 必须在 1..27")
	}
	if c.DeckStrategy == 1 && len(c.PatternWeights) != 9 {
		return c, fmt.Errorf("patternWeights 必须是 9 个权重")
	}
	if len(c.FacePresets) == 0 || string(c.FacePresets) == "null" {
		return c, fmt.Errorf("facePresets 必填")
	}
	if len(c.BackPresets) == 0 || string(c.BackPresets) == "null" {
		return c, fmt.Errorf("backPresets 必填")
	}
	return c, nil
}

func validateExtRules(cfg poolConfig) error {
	if cfg.InitialHandSize != nil && (*cfg.InitialHandSize < 1 || *cfg.InitialHandSize > 9) {
		return fmt.Errorf("initialHandSize 必须在 1..9")
	}
	if cfg.PairSize != nil && (*cfg.PairSize < 2 || *cfg.PairSize > 6) {
		return fmt.Errorf("pairSize 必须在 2..6")
	}
	if cfg.ReplenishCount != nil && (*cfg.ReplenishCount < 0 || *cfg.ReplenishCount > 54) {
		return fmt.Errorf("replenishCount 必须在 0..54")
	}
	for name, value := range map[string]*int64{
		"destinyIncome":        cfg.DestinyIncome,
		"doubleDestinyBuff":    cfg.DoubleDestinyBuff,
		"destinyReplenishCost": cfg.DestinyReplenishCost,
	} {
		if value != nil && *value < 0 {
			return fmt.Errorf("%s 不能为负", name)
		}
	}
	for name, value := range map[string]*int64{
		"destinyDoubleEnabled": cfg.DestinyDoubleEnabled,
		"resumeEnabled":        cfg.ResumeEnabled,
		"hostModeEnabled":      cfg.HostModeEnabled,
	} {
		if value != nil && *value != 0 && *value != 1 {
			return fmt.Errorf("%s 只能是 0 或 1", name)
		}
	}
	return nil
}

// Validate 校验对对碰赏池配置。
func Validate(in *play.CreatePlayPoolDraftReq) error {
	cfg, err := parsePoolConfig(in.ConfigJson)
	if err != nil {
		return abortf("记忆翻牌 configJson 非法: %v", err)
	}
	if err := validateExtRules(cfg); err != nil {
		return abortf("记忆翻牌全局规则非法: %v", err)
	}
	pairs := map[int64]bool{}
	skus := map[int64]bool{}
	for _, p := range in.Prizes {
		if p.PrizeType == 3 || p.ChildPoolId > 0 || p.HasParent {
			return abortf("记忆翻牌奖 %s 不支持子赏/箱子类型", p.Name)
		}
		if p.SpecialKind != "" {
			return abortf("记忆翻牌不支持 specialKind=%s", p.SpecialKind)
		}
		if p.PrizeType == 2 && p.SkuId > 0 {
			if skus[p.SkuId] {
				return abortf("记忆翻牌同一商品不能重复配置：%s", p.Name)
			}
			skus[p.SkuId] = true
		}
		maxTarget := cfg.RoundsPerPurchase * cfg.MaxPairCount
		if p.TargetValue < 0 || p.TargetValue > maxTarget {
			return abortf("记忆翻牌奖 %s 的 targetValue 必须在 0..%d", p.Name, maxTarget)
		}
		if pairs[p.TargetValue] {
			return abortf("记忆翻牌 targetValue 重复: %d", p.TargetValue)
		}
		pairs[p.TargetValue] = true
		if p.Weight <= 0 {
			return abortf("记忆翻牌奖 %s 权重必须大于 0", p.Name)
		}
		if p.PrizeType == 2 && (p.CashFen > 0 || p.PointsAmount > 0 || p.CouponTemplateNo != "") {
			return abortf("记忆翻牌实物奖 %s 不能同时配置现金/积分/券", p.Name)
		}
	}
	return nil
}

// Materialize 把当前配置投影到对对碰运行表。
func Materialize(db *gorm.DB, v *gamemodelnc.PlayPoolVersion, prizes []gamemodelnc.PlayPoolPrize) error {
	cfg, err := parsePoolConfig(v.ConfigJson)
	if err != nil {
		return status.Error(codes.InvalidArgument, "记忆翻牌 configJson 非法: "+err.Error())
	}
	weightsJSON, err := json.Marshal(cfg.PatternWeights)
	if err != nil {
		return err
	}
	facePresets := string(cfg.FacePresets)
	if facePresets == "" || facePresets == "null" {
		facePresets = "[]"
	}
	backPresets := string(cfg.BackPresets)
	if backPresets == "" || backPresets == "null" {
		backPresets = "[]"
	}

	store := repo.NewMemoryMatchAdminStore(db)
	global, globalErr := store.GetGlobalRules(context.Background())
	followGlobal := cfg.FollowGlobal == nil || *cfg.FollowGlobal
	initialHand := int64(9)
	pairSize := int64(2)
	replenish := int64(1)
	destinyDouble := int64(1)
	destinyIncome := int64(1)
	doubleBuff := int64(1)
	destinyCost := int64(1)
	resume := int64(1)
	hostMode := int64(1)
	secondEnabled := cfg.SecondDestinyEnabled
	championMin := cfg.ChampionMinTotalPairs
	championBps := cfg.ChampionShareBps
	if globalErr == nil {
		initialHand = global.InitialHandCount
		pairSize = global.PairSize
		replenish = global.ReplenishCount
		destinyDouble = global.DestinyDoubleEnabled
		destinyIncome = global.DestinyIncome
		doubleBuff = global.DoubleDestinyBuff
		destinyCost = global.DestinyReplenishCost
		resume = global.ResumeEnabled
		hostMode = global.HostModeEnabled
		secondEnabled = global.SecondDestinyEnabled
		if hostMode == 1 {
			championMin = global.HostMinPairs
			championBps = global.HostShareBps
		} else {
			championMin, championBps = 0, 0
		}
	}
	if !followGlobal {
		if cfg.InitialHandSize != nil {
			initialHand = *cfg.InitialHandSize
		}
		if cfg.PairSize != nil {
			pairSize = *cfg.PairSize
		}
		if cfg.ReplenishCount != nil {
			replenish = *cfg.ReplenishCount
		}
		if cfg.DestinyDoubleEnabled != nil {
			destinyDouble = *cfg.DestinyDoubleEnabled
		}
		if cfg.DestinyIncome != nil {
			destinyIncome = *cfg.DestinyIncome
		}
		if cfg.DoubleDestinyBuff != nil {
			doubleBuff = *cfg.DoubleDestinyBuff
		}
		if cfg.DestinyReplenishCost != nil {
			destinyCost = *cfg.DestinyReplenishCost
		}
		if cfg.ResumeEnabled != nil {
			resume = *cfg.ResumeEnabled
		}
		if cfg.HostModeEnabled != nil {
			hostMode = *cfg.HostModeEnabled
		}
		if hostMode != 1 {
			championMin, championBps = 0, 0
		}
	}
	if followGlobal {
		if faces, backs, ok := presetsFromAppearances(db); ok {
			facePresets, backPresets = faces, backs
		}
	}

	entries := make([]gamemodel.MemoryMatchEntries, 0, len(prizes))
	for _, p := range prizes {
		kind := assetKind(&p)
		if p.PrizeType == 2 {
			kind = prizeGoods
		}
		entries = append(entries, gamemodel.MemoryMatchEntries{
			ConfigId:         v.PoolId,
			Name:             p.Name,
			TotalPairCount:   int64(p.TargetValue),
			Weight:           p.Weight,
			PrizeKind:        kind,
			CashFen:          p.CashFen,
			PointsAmount:     p.PointsAmount,
			CouponTemplateNo: p.CouponTemplateNo,
			SkuId:            p.SkuId,
			Quantity:         int64(p.Quantity),
			Remaining:        int64(p.Remaining),
			IsPrize:          int64(p.IsPrize),
		})
	}
	now := time.Now()
	if err := upsertConfig(db, &gamemodel.MemoryMatchConfigs{
		Id:                    v.PoolId,
		Name:                  v.Name,
		RoundsPerPurchase:     cfg.RoundsPerPurchase,
		MaxPairCount:          cfg.MaxPairCount,
		PurchasePriceMinor:    v.PriceFen,
		WalletKind:            cfg.WalletKind,
		SecondDestinyEnabled:  secondEnabled,
		DeckStrategy:          cfg.DeckStrategy,
		PatternWeightsJson:    string(weightsJSON),
		ExactMinPairCount:     cfg.ExactMinPairCount,
		ExactMaxPairCount:     cfg.ExactMaxPairCount,
		ExactAttemptLimit:     cfg.ExactAttemptLimit,
		FacePresetsJson:       facePresets,
		BackPresetsJson:       backPresets,
		DefaultFacePresetId:   cfg.DefaultFacePresetId,
		DefaultBackPresetId:   cfg.DefaultBackPresetId,
		ChampionMinTotalPairs: championMin,
		ChampionShareBps:      championBps,
		Status:                1,
		CreatedAt:             now,
		UpdatedAt:             now,
	}, []string{"name", "rounds_per_purchase", "max_pair_count", "purchase_price_minor", "wallet_kind", "second_destiny_enabled", "deck_strategy", "pattern_weights_json", "exact_min_pair_count", "exact_max_pair_count", "exact_attempt_limit", "face_presets_json", "back_presets_json", "default_face_preset_id", "default_back_preset_id", "champion_min_total_pairs", "champion_share_bps", "status", "updated_at"}); err != nil {
		return err
	}
	if err := db.Model(&gamemodel.MemoryMatchConfigs{}).Where("id = ?", v.PoolId).Updates(map[string]any{
		"follow_global":          boolToInt(followGlobal),
		"initial_hand_size":      initialHand,
		"pair_size":              pairSize,
		"replenish_count":        replenish,
		"destiny_double_enabled": destinyDouble,
		"destiny_income":         destinyIncome,
		"double_destiny_buff":    doubleBuff,
		"destiny_replenish_cost": destinyCost,
		"resume_enabled":         resume,
		"host_mode_enabled":      hostMode,
	}).Error; err != nil {
		return err
	}
	if err := db.Where("config_id = ?", v.PoolId).Delete(&gamemodel.MemoryMatchEntries{}).Error; err != nil {
		return err
	}
	if len(entries) == 0 {
		return status.Error(codes.InvalidArgument, "记忆翻牌没有奖档")
	}
	return db.Create(&entries).Error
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

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func upsertConfig(db *gorm.DB, row interface{}, columns []string) error {
	return db.Clauses(clause.OnConflict{DoUpdates: clause.AssignmentColumns(columns)}).Create(row).Error
}

// presetsFromAppearances 把外观池中的 9 个卡面 + 卡背组装为默认外观预设。
func presetsFromAppearances(db *gorm.DB) (string, string, bool) {
	store := repo.NewMemoryMatchAdminStore(db)
	facesRows, _, err := store.ListAppearances(context.Background(), 1, 1, "", 1, 200)
	if err != nil {
		return "", "", false
	}
	faces := make([]memorymatch.FaceItem, 0, 9)
	for _, row := range facesRows {
		faces = append(faces, memorymatch.FaceItem{
			PatternID: int32(len(faces) + 1),
			Name:      row.Name,
			ImageURL:  row.ImageURL,
		})
		if len(faces) == 9 {
			break
		}
	}
	if len(faces) < 9 {
		return "", "", false
	}
	backsRows, _, err := store.ListAppearances(context.Background(), 2, 1, "", 1, 20)
	if err != nil {
		return "", "", false
	}
	backURL, backBg := "", ""
	if len(backsRows) > 0 {
		backURL = backsRows[0].ImageURL
		backBg = backsRows[0].BackImageURL
	}
	facePresets := []memorymatch.FacePreset{{PresetID: 1, Name: "默认", Faces: faces}}
	backPresets := []memorymatch.BackPreset{{
		PresetID: 1, Name: "默认", BackImageURL: backURL, FaceBackgroundImageURL: backBg,
	}}
	faceJSON, err := json.Marshal(facePresets)
	if err != nil {
		return "", "", false
	}
	backJSON, err := json.Marshal(backPresets)
	if err != nil {
		return "", "", false
	}
	return string(faceJSON), string(backJSON), true
}

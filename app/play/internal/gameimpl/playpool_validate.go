package gameimpl

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	modeComboChain "gacha_srv/app/play/internal/modes/combochain"
	modeDig "gacha_srv/app/play/internal/modes/dig"
	modeFullCar "gacha_srv/app/play/internal/modes/fullcar"
	modeGashapon "gacha_srv/app/play/internal/modes/gashapon"
	modeGroupBuy "gacha_srv/app/play/internal/modes/groupbuy"
	modeMemoryMatch "gacha_srv/app/play/internal/modes/memorymatch"
	"gacha_srv/app/play/play"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ══════════════ 统一玩赏池：校验与配置解析 ═══════════════

var (
	validPlayModes        = map[string]bool{"gashapon": true, "fullcar": true, "combochain": true, "dig": true, "groupbuy": true, "memorymatch": true}
	playPoolSpecialKindRe = regexp.MustCompile(`^[A-Z0-9_]{1,16}$`)
)

func abortf(format string, args ...interface{}) error {
	return status.Error(codes.InvalidArgument, fmt.Sprintf(format, args...))
}

func validatePlayPoolDraft(in *play.CreatePlayPoolDraftReq) error {
	if !validPlayModes[in.Mode] {
		return abortf("未知玩法")
	}
	if strings.TrimSpace(in.Name) == "" {
		return abortf("主题名称必填")
	}
	if in.PriceFen < 0 {
		return abortf("价格不能为负")
	}
	if len(in.Prizes) == 0 {
		return abortf("奖品不能为空")
	}
	if in.ConfigJson != "" && !json.Valid([]byte(in.ConfigJson)) {
		return abortf("configJson 不是合法 JSON")
	}

	seen := map[int64]bool{}
	for _, p := range in.Prizes {
		if p == nil {
			return abortf("奖品不能为空")
		}
		if p.PrizeIndex < 0 || seen[p.PrizeIndex] {
			return abortf("prizeIndex 重复或非法")
		}
		seen[p.PrizeIndex] = true
		if strings.TrimSpace(p.Name) == "" {
			return abortf("奖品名必填")
		}
		if p.Weight < 0 || p.Quantity < -1 || p.Remaining < -1 {
			return abortf("权重/数量非法")
		}
		if p.SpecialKind != "" {
			kind := strings.ToUpper(p.SpecialKind)
			if !playPoolSpecialKindRe.MatchString(kind) {
				return abortf("specialKind 非法: %s", p.SpecialKind)
			}
			p.SpecialKind = kind
		}
		switch p.PrizeType {
		case 0, 1:
		case 2:
			if p.SkuId <= 0 {
				return abortf("实物奖 %s 缺少 skuId", p.Name)
			}
		case 3:
			if p.ChildPoolId <= 0 {
				return abortf("箱子奖 %s 缺少 childPoolId", p.Name)
			}
		default:
			return abortf("prizeType 非法: %d", p.PrizeType)
		}
		if p.ExtraJson != "" && !json.Valid([]byte(p.ExtraJson)) {
			return abortf("奖品 %s 的 extraJson 不是合法 JSON", p.Name)
		}
	}

	switch in.Mode {
	case "gashapon":
		return modeGashapon.Validate(in)
	case "fullcar":
		return modeFullCar.Validate(in)
	case "combochain":
		return modeComboChain.Validate(in)
	case "dig":
		return modeDig.Validate(in)
	case "groupbuy":
		return modeGroupBuy.Validate(in)
	case "memorymatch":
		return modeMemoryMatch.Validate(in)
	}
	return nil
}

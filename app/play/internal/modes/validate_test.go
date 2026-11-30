package modes_test

import (
	"testing"

	"gacha_srv/app/play/internal/modes/combochain"
	"gacha_srv/app/play/internal/modes/dig"
	"gacha_srv/app/play/internal/modes/fullcar"
	"gacha_srv/app/play/internal/modes/gashapon"
	"gacha_srv/app/play/internal/modes/groupbuy"
	"gacha_srv/app/play/internal/modes/memorymatch"
	"gacha_srv/app/play/play"
)

func draft(mode, config string, prizes ...*play.PlayPoolPrize) *play.CreatePlayPoolDraftReq {
	return &play.CreatePlayPoolDraftReq{Mode: mode, Name: "test", ConfigJson: config, Prizes: prizes}
}

func TestModeValidateValid(t *testing.T) {
	cases := []struct {
		name  string
		check func() error
	}{
		{"memorymatch", func() error {
			return memorymatch.Validate(draft("memorymatch",
				`{"followGlobal":true,"roundsPerPurchase":3,"maxPairCount":3,"patternWeights":[1,1,1,1,1,1,1,1,1],"facePresets":[],"backPresets":[]}`,
				&play.PlayPoolPrize{PrizeIndex: 0, PrizeType: 1, Name: "谢谢参与", TargetValue: 0, Weight: 1, Quantity: -1},
				&play.PlayPoolPrize{PrizeIndex: 1, PrizeType: 1, Name: "积分", TargetValue: 3, Weight: 1, Quantity: 1, IsPrize: true, PointsAmount: 10},
			))
		}},
		{"gashapon", func() error {
			return gashapon.Validate(draft("gashapon", "{}",
				&play.PlayPoolPrize{PrizeIndex: 0, PrizeType: 1, Name: "普通", Weight: 1, Quantity: 5, IsPrize: true, PointsAmount: 10},
				&play.PlayPoolPrize{PrizeIndex: 1, PrizeType: 1, Name: "Last", SpecialKind: "LAST", Weight: 1, Quantity: 1, IsPrize: true, CashFen: 100},
			))
		}},
		{"fullcar", func() error {
			return fullcar.Validate(draft("fullcar", `{"seatCount":4}`,
				&play.PlayPoolPrize{PrizeIndex: 0, PrizeType: 1, Name: "普通", Weight: 1, Quantity: 4, IsPrize: true, CashFen: 100},
				&play.PlayPoolPrize{PrizeIndex: 1, PrizeType: 1, Name: "结算", SpecialKind: "SETTLEMENT", TargetValue: 1, Weight: 1, Quantity: 1, IsPrize: true, CashFen: 100},
			))
		}},
		{"combochain", func() error {
			return combochain.Validate(draft("combochain", `{"ticketsPerCar":2,"totalCars":10,"tierTriggerProbabilityBps":300}`,
				&play.PlayPoolPrize{PrizeIndex: 0, PrizeType: 1, Name: "全局", SpecialKind: "GLOBAL", TargetValue: 0, Weight: 1, Quantity: 1, IsPrize: true, CashFen: 100},
			))
		}},
		{"dig", func() error {
			return dig.Validate(draft("dig", `{"cellCount":9}`,
				&play.PlayPoolPrize{PrizeIndex: 0, PrizeType: 1, Name: "格0", TargetValue: 0, Weight: 1, Quantity: 1, IsPrize: true, CashFen: 100},
			))
		}},
		{"groupbuy", func() error {
			return groupbuy.Validate(draft("groupbuy", `{"targetBetCount":3,"perBetAwardLimit":0}`,
				&play.PlayPoolPrize{PrizeIndex: 0, PrizeType: 1, Name: "普通", Weight: 1, Quantity: 3, IsPrize: true, CashFen: 100},
				&play.PlayPoolPrize{PrizeIndex: 1, PrizeType: 1, Name: "幸运", SpecialKind: "LUCKY", Weight: 1, Quantity: 1, IsPrize: true, CashFen: 100},
			))
		}},
	}
	for _, c := range cases {
		if err := c.check(); err != nil {
			t.Fatalf("%s valid draft rejected: %v", c.name, err)
		}
	}
}

func TestModeValidateInvalid(t *testing.T) {
	if err := gashapon.Validate(draft("gashapon", "{}",
		&play.PlayPoolPrize{PrizeIndex: 0, PrizeType: 1, Name: "普通", Weight: 1, Quantity: 5, IsPrize: true, PointsAmount: 10},
	)); err == nil {
		t.Fatal("gashapon without special should be rejected")
	}
	if err := memorymatch.Validate(draft("memorymatch",
		`{"roundsPerPurchase":3,"maxPairCount":3,"patternWeights":[1,1,1,1,1,1,1,1,1],"facePresets":[],"backPresets":[]}`,
		&play.PlayPoolPrize{PrizeIndex: 0, PrizeType: 1, Name: "奖", TargetValue: 1, Weight: 1, Quantity: 1, IsPrize: true, PointsAmount: 10},
		&play.PlayPoolPrize{PrizeIndex: 1, PrizeType: 1, Name: "重复", TargetValue: 1, Weight: 1, Quantity: 1, IsPrize: true, PointsAmount: 10},
	)); err == nil {
		t.Fatal("duplicate memorymatch target should be rejected")
	}
	if err := dig.Validate(draft("dig", `{"cellCount":9}`,
		&play.PlayPoolPrize{PrizeIndex: 0, PrizeType: 1, Name: "越界", TargetValue: 9, Weight: 1, Quantity: 1, IsPrize: true, CashFen: 100},
	)); err == nil {
		t.Fatal("dig cell out of range should be rejected")
	}
}

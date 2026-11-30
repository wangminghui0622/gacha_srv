// Package modes 是玩法包注册表。

package modes

import (
	"gacha_srv/app/play/internal/modes/combochain"
	"gacha_srv/app/play/internal/modes/dig"
	"gacha_srv/app/play/internal/modes/fullcar"
	"gacha_srv/app/play/internal/modes/gashapon"
	"gacha_srv/app/play/internal/modes/groupbuy"
	"gacha_srv/app/play/internal/modes/memorymatch"
	"gacha_srv/app/play/internal/playpool"
	"gacha_srv/app/play/play"

	"gorm.io/gorm"
)

// RuntimeOps 是玩法运行表操作集合，由各玩法包自行实现。
type RuntimeOps struct {
	Validate                 func(in *play.CreatePlayPoolReq) error
	TotalPairCountFromTarget bool
	Disable                  func(db *gorm.DB, poolID int64) error
	Reset                    func(db *gorm.DB, poolID int64) error
	Delete                   func(db *gorm.DB, poolID int64) error
	Materialize              func(db *gorm.DB, pool *playpool.Pool) error
}

var registry = map[string]RuntimeOps{
	"gashapon": {
		Validate:    gashapon.Validate,
		Disable:     gashapon.DisableRuntime,
		Reset:       gashapon.ResetRuntime,
		Delete:      gashapon.DeleteRuntime,
		Materialize: gashapon.Materialize,
	},
	"fullcar": {
		Validate:    fullcar.Validate,
		Disable:     fullcar.DisableRuntime,
		Reset:       fullcar.ResetRuntime,
		Delete:      fullcar.DeleteRuntime,
		Materialize: fullcar.Materialize,
	},
	"combochain": {
		Validate:    combochain.Validate,
		Disable:     combochain.DisableRuntime,
		Reset:       combochain.ResetRuntime,
		Delete:      combochain.DeleteRuntime,
		Materialize: combochain.Materialize,
	},
	"dig": {
		Validate:    dig.Validate,
		Disable:     dig.DisableRuntime,
		Reset:       dig.ResetRuntime,
		Delete:      dig.DeleteRuntime,
		Materialize: dig.Materialize,
	},
	"groupbuy": {
		Validate:    groupbuy.Validate,
		Disable:     groupbuy.DisableRuntime,
		Reset:       groupbuy.ResetRuntime,
		Delete:      groupbuy.DeleteRuntime,
		Materialize: groupbuy.Materialize,
	},
	"memorymatch": {
		Validate:                 memorymatch.Validate,
		TotalPairCountFromTarget: true,
		Disable:                  memorymatch.DisableRuntime,
		Reset:                    memorymatch.ResetRuntime,
		Delete:                   memorymatch.DeleteRuntime,
		Materialize:              memorymatch.Materialize,
	},
}

var order = []string{"memorymatch", "gashapon", "fullcar", "combochain", "dig", "groupbuy"}

// Codes 返回全部已注册玩法（固定顺序）。
func Codes() []string { return append([]string(nil), order...) }

// Runtime 返回玩法运行表操作。
func Runtime(mode string) (RuntimeOps, bool) {
	ops, ok := registry[mode]
	return ops, ok
}

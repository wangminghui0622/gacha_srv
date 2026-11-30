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

	"gorm.io/gorm"
)

// RuntimeOps 是玩法运行表操作集合，由各玩法包自行实现。
type RuntimeOps struct {
	Disable     func(db *gorm.DB, poolID int64) error
	Reset       func(db *gorm.DB, poolID int64) error
	Delete      func(db *gorm.DB, poolID int64) error
	Materialize func(db *gorm.DB, pool *playpool.Pool) error
}

var registry = map[string]RuntimeOps{
	"gashapon": {
		Disable:     gashapon.DisableRuntime,
		Reset:       gashapon.ResetRuntime,
		Delete:      gashapon.DeleteRuntime,
		Materialize: gashapon.Materialize,
	},
	"fullcar": {
		Disable:     fullcar.DisableRuntime,
		Reset:       fullcar.ResetRuntime,
		Delete:      fullcar.DeleteRuntime,
		Materialize: fullcar.Materialize,
	},
	"combochain": {
		Disable:     combochain.DisableRuntime,
		Reset:       combochain.ResetRuntime,
		Delete:      combochain.DeleteRuntime,
		Materialize: combochain.Materialize,
	},
	"dig": {
		Disable:     dig.DisableRuntime,
		Reset:       dig.ResetRuntime,
		Delete:      dig.DeleteRuntime,
		Materialize: dig.Materialize,
	},
	"groupbuy": {
		Disable:     groupbuy.DisableRuntime,
		Reset:       groupbuy.ResetRuntime,
		Delete:      groupbuy.DeleteRuntime,
		Materialize: groupbuy.Materialize,
	},
	"memorymatch": {
		Disable:     memorymatch.DisableRuntime,
		Reset:       memorymatch.ResetRuntime,
		Delete:      memorymatch.DeleteRuntime,
		Materialize: memorymatch.Materialize,
	},
}

// Runtime 返回玩法运行表操作。
func Runtime(mode string) (RuntimeOps, bool) {
	ops, ok := registry[mode]
	return ops, ok
}

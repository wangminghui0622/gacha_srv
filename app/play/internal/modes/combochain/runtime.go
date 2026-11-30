package combochain

import (
	gamemodel "gacha_srv/pkg/model/gacha_play"
	gamemodelnc "gacha_srv/pkg/model_nocache/gacha_play"

	"gorm.io/gorm"
)

// DisableRuntime 下架/作废时停止运行态展示。
func DisableRuntime(db *gorm.DB, poolID int64) error {
	return db.Table("combo_chain_configs").Where("id = ?", poolID).Update("status", 0).Error
}

// ResetRuntime 发布前重置运行态；历史记录保留。
func ResetRuntime(db *gorm.DB, poolID int64) error {
	return db.Where("config_id = ?", poolID).Delete(&gamemodelnc.ComboChainState{}).Error
}

// DeleteRuntime 删除赏池时清理运行态配置、连击和状态。
func DeleteRuntime(db *gorm.DB, poolID int64) error {
	if err := db.Where("config_id = ?", poolID).Delete(&gamemodelnc.ComboChainStreaks{}).Error; err != nil {
		return err
	}
	if err := db.Where("config_id = ?", poolID).Delete(&gamemodelnc.ComboChainState{}).Error; err != nil {
		return err
	}
	return db.Where("id = ?", poolID).Delete(&gamemodel.ComboChainConfigs{}).Error
}

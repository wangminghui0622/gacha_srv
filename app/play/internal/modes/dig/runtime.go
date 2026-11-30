package dig

import (
	gamemodel "gacha_srv/pkg/model/gacha_play"

	"gorm.io/gorm"
)

// DisableRuntime 下架/作废时停止运行态展示。
func DisableRuntime(db *gorm.DB, poolID int64) error {
	return db.Table("dig_box_configs").Where("id = ?", poolID).Update("status", 0).Error
}

// ResetRuntime 挖宝没有独立状态表，发布时只替换格子。
func ResetRuntime(_ *gorm.DB, _ int64) error { return nil }

// DeleteRuntime 删除赏池时清理运行态配置和格子。
func DeleteRuntime(db *gorm.DB, poolID int64) error {
	if err := db.Where("config_id = ?", poolID).Delete(&gamemodel.DigBoxCells{}).Error; err != nil {
		return err
	}
	return db.Where("id = ?", poolID).Delete(&gamemodel.DigBoxConfigs{}).Error
}

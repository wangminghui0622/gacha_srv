package memorymatch

import (
	gamemodel "gacha_srv/pkg/model/gacha_play"

	"gorm.io/gorm"
)

// DisableRuntime 下架/作废时停止运行态展示。
func DisableRuntime(db *gorm.DB, poolID int64) error {
	return db.Table("memory_match_configs").Where("id = ?", poolID).Update("status", 0).Error
}

// ResetRuntime 对对碰没有独立状态表，发布时只替换奖档。
func ResetRuntime(_ *gorm.DB, _ int64) error { return nil }

// DeleteRuntime 删除赏池时清理运行态配置和奖档。
func DeleteRuntime(db *gorm.DB, poolID int64) error {
	if err := db.Where("config_id = ?", poolID).Delete(&gamemodel.MemoryMatchEntries{}).Error; err != nil {
		return err
	}
	return db.Where("id = ?", poolID).Delete(&gamemodel.MemoryMatchConfigs{}).Error
}

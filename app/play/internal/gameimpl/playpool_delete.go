package gameimpl

import (
	"fmt"

	"gacha_srv/app/play/internal/modes"

	"gorm.io/gorm"
)

// deleteModeRuntime 删除赏池对应的运行态配置/条目/状态；历史记录保留。
// 只允许 DRAFT/OFFLINE/VOID 池调用，禁止删除 LIVE 池。
func deleteModeRuntime(tx *gorm.DB, mode string, poolID int64) error {
	ops, ok := modes.Runtime(mode)
	if !ok {
		return fmt.Errorf("未知玩法: %s", mode)
	}
	return ops.Delete(tx, poolID)
}

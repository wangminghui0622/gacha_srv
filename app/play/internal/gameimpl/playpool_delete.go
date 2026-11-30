package gameimpl

import (
	"fmt"

	"gorm.io/gorm"
)

// deleteModeRuntime 删除赏池对应的运行态配置/条目/状态；历史记录保留。
// 只允许 DRAFT/OFFLINE/VOID 池调用，禁止删除 LIVE 池。
func deleteModeRuntime(tx *gorm.DB, mode string, poolID int64) error {
	type stmt struct {
		query string
		arg   int64
	}
	var stmts []stmt
	switch mode {
	case "memorymatch":
		stmts = []stmt{
			{"DELETE FROM memory_match_entries WHERE config_id = ?", poolID},
			{"DELETE FROM memory_match_configs WHERE id = ?", poolID},
		}
	case "gashapon":
		stmts = []stmt{
			{"DELETE FROM gashapon_entries WHERE config_id = ?", poolID},
			{"DELETE FROM gashapon_lucky_assignments WHERE config_id = ?", poolID},
			{"DELETE FROM gashapon_state WHERE config_id = ?", poolID},
			{"DELETE FROM gashapon_configs WHERE id = ?", poolID},
		}
	case "fullcar":
		stmts = []stmt{
			{"DELETE FROM full_car_entries WHERE config_id = ?", poolID},
			{"DELETE FROM full_car_state WHERE config_id = ?", poolID},
			{"DELETE FROM full_car_configs WHERE id = ?", poolID},
		}
	case "combochain":
		stmts = []stmt{
			{"DELETE FROM combo_chain_streaks WHERE config_id = ?", poolID},
			{"DELETE FROM combo_chain_state WHERE config_id = ?", poolID},
			{"DELETE FROM combo_chain_configs WHERE id = ?", poolID},
		}
	case "dig":
		stmts = []stmt{
			{"DELETE FROM dig_box_cells WHERE config_id = ?", poolID},
			{"DELETE FROM dig_box_configs WHERE id = ?", poolID},
		}
	case "groupbuy":
		stmts = []stmt{
			{"DELETE FROM group_buy_entries WHERE config_id = ?", poolID},
			{"DELETE FROM group_buy_state WHERE config_id = ?", poolID},
			{"DELETE FROM group_buy_configs WHERE id = ?", poolID},
		}
	default:
		return fmt.Errorf("未知玩法: %s", mode)
	}
	for _, s := range stmts {
		if err := tx.Exec(s.query, s.arg).Error; err != nil {
			return err
		}
	}
	return nil
}

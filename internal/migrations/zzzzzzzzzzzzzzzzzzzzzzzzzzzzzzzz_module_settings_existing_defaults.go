package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// 2026-11-21 PBL-006 模块默认值口径落地：可选模块默认值改为「关」（新安装最小化启用）。
// 对存量数据库（已有用户账号）把当时的有效状态——全部可选模块均启用——固化为显式
// module_settings 全局记录（user = ''），升级后行为不变；全新数据库（尚无用户，处于
// 首次运行向导之前）不写记录，直接走新默认值：可选模块默认关闭，由用户按需开启。
func init() {
	m.Register(func(app core.App) error {
		users, err := app.FindRecordsByFilter("users", "", "", 1, 0)
		if err != nil {
			return err
		}
		if len(users) == 0 {
			// 全新安装：保持无记录，让可选模块走新的「默认关闭」。
			return nil
		}
		collection, err := app.FindCollectionByNameOrId("module_settings")
		if err != nil {
			return err
		}
		optional := []string{
			"smarthome",
			"asset-monitoring",
			"client-monitoring",
			"website-monitoring",
			"asset-presence",
			"network-topology",
			"alerts",
			"notifications",
			"agent-management",
		}
		for _, moduleID := range optional {
			existing, err := app.FindRecordsByFilter(
				"module_settings",
				"user = '' && module_id = {:module}",
				"module_id",
				1,
				0,
				map[string]any{"module": moduleID},
			)
			if err != nil {
				return err
			}
			if len(existing) > 0 {
				continue
			}
			// 该模块已有按用户的显式设置时，用户记录本就覆盖默认值，不插全局记录去覆盖用户偏好。
			perUser, err := app.FindRecordsByFilter(
				"module_settings",
				"module_id = {:module} && user != ''",
				"module_id",
				1,
				0,
				map[string]any{"module": moduleID},
			)
			if err != nil {
				return err
			}
			if len(perUser) > 0 {
				continue
			}
			record := core.NewRecord(collection)
			record.Set("user", "")
			record.Set("module_id", moduleID)
			record.Set("enabled", true)
			if err := app.Save(record); err != nil {
				return err
			}
		}
		return nil
	}, func(app core.App) error {
		// 回滚：移除本迁移写入的全局固化记录，恢复「无记录 = 默认值」语义。
		optional := []string{
			"smarthome",
			"asset-monitoring",
			"client-monitoring",
			"website-monitoring",
			"asset-presence",
			"network-topology",
			"alerts",
			"notifications",
			"agent-management",
		}
		for _, moduleID := range optional {
			records, err := app.FindRecordsByFilter(
				"module_settings",
				"user = '' && module_id = {:module}",
				"module_id",
				-1,
				0,
				map[string]any{"module": moduleID},
			)
			if err != nil {
				return err
			}
			for _, record := range records {
				if err := app.Delete(record); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

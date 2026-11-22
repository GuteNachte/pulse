package hub_test

import (
	"fmt"
	"testing"

	"github.com/pocketbase/pocketbase/core"
	"github.com/stretchr/testify/require"

	pulseTests "gutenacht.site/pulse/server/tests"
)

// PBL-016 高级设置「清理全部监控数据」：
// 管理员调用后四张监控历史表清空，资产/账号/审计保留；非管理员与只读账号 403。
func TestClearMonitoringData(t *testing.T) {
	hub, admin := pulseTests.GetHubWithUser(t)
	defer hub.Cleanup()
	app := hub.TestApp

	// 把测试用户提升为管理员（StartHub 已注册全部路由）
	admin.Set("role", "admin")
	require.NoError(t, app.Save(admin))

	// 普通成员 / 只读账号
	usersCol, err := app.FindCachedCollectionByNameOrId("users")
	require.NoError(t, err)
	member := core.NewRecord(usersCol)
	member.Set("email", "clear-member@example.com")
	member.Set("password", "password123")
	member.Set("role", "user")
	member.Set("verified", true)
	require.NoError(t, app.Save(member))
	readonly := core.NewRecord(usersCol)
	readonly.Set("email", "clear-readonly@example.com")
	readonly.Set("password", "password123")
	readonly.Set("role", "readonly")
	readonly.Set("verified", true)
	require.NoError(t, app.Save(readonly))

	adminToken, err := admin.NewAuthToken()
	require.NoError(t, err)
	memberToken, err := member.NewAuthToken()
	require.NoError(t, err)
	readonlyToken, err := readonly.NewAuthToken()
	require.NoError(t, err)

	// 种子：一台系统 + 四张监控历史表各 3 条 + 一条既有审计
	user := admin
	system, err := pulseTests.CreateRecord(app, "systems", map[string]any{
		"name":   "clear-test-system",
		"status": "up",
		"users":  []string{user.Id},
	})
	require.NoError(t, err)

	monitor, err := pulseTests.CreateRecord(app, "website_monitors", map[string]any{
		"user":             user.Id,
		"system":           system.Id,
		"name":             "Clear Test Site",
		"url":              "https://example.com",
		"interval_seconds": 60,
		"timeout_seconds":  5,
		"enabled":          true,
	})
	require.NoError(t, err)

	seedRows := func(prefix string, table string, fields map[string]any) {
		t.Helper()
		for i := 0; i < 3; i++ {
			fields["id"] = fmt.Sprintf("%s%09d", prefix, i) // PocketBase 记录 id 恰好 15 字符
			_, err := pulseTests.CreateRecord(app, table, fields)
			require.NoError(t, err, "seed "+table)
		}
	}
	seedRows("ssseed", "system_stats", map[string]any{"system": system.Id, "type": "480m", "stats": `{"cpu": 50.0}`})
	seedRows("csseed", "container_stats", map[string]any{"system": system.Id, "type": "480m", "stats": `[{"name": "nginx", "cpu": 1.0, "mem": 128}]`})
	seedRows("wmseed", "website_monitor_checks", map[string]any{"user": user.Id, "monitor": monitor.Id, "status": "up"})
	seedRows("ahseed", "alerts_history", map[string]any{"user": user.Id, "system": system.Id, "name": "CPU", "value": 42.0})

	auditCol, err := app.FindCachedCollectionByNameOrId("operation_audit")
	require.NoError(t, err)
	seedAudit := core.NewRecord(auditCol)
	seedAudit.Set("action", "seed_probe")
	seedAudit.Set("target", "seed")
	seedAudit.Set("result", "success")
	require.NoError(t, app.Save(seedAudit))

	countRows := func(table string) int {
		records, err := app.FindRecordsByFilter(table, "", "", -1, 0)
		require.NoError(t, err, "count "+table)
		return len(records)
	}
	require.Equal(t, 3, countRows("system_stats"))

	// 普通成员 → 403
	res := pulseTests.PerformTestAPIRequest(t, hub.TestApp, "POST", "/api/pulse/maintenance/clear-monitoring-data", nil, map[string]string{
		"Authorization": memberToken,
	})
	require.Equal(t, 403, res.Status, res.Body)

	// 只读账号 → 403
	res = pulseTests.PerformTestAPIRequest(t, hub.TestApp, "POST", "/api/pulse/maintenance/clear-monitoring-data", nil, map[string]string{
		"Authorization": readonlyToken,
	})
	require.Equal(t, 403, res.Status, res.Body)

	// 清理前表里仍有数据（403 的调用不应产生副作用）
	require.Equal(t, 3, countRows("system_stats"))

	// 管理员 → 200 + 计数
	res = pulseTests.PerformTestAPIRequest(t, hub.TestApp, "POST", "/api/pulse/maintenance/clear-monitoring-data", nil, map[string]string{
		"Authorization": adminToken,
	})
	require.Equal(t, 200, res.Status, res.Body)
	require.Contains(t, res.Body, `"systemStats":3`)
	require.Contains(t, res.Body, `"containerStats":3`)
	require.Contains(t, res.Body, `"websiteMonitorChecks":3`)
	require.Contains(t, res.Body, `"alertsHistory":3`)

	// 四张监控历史表清空
	require.Equal(t, 0, countRows("system_stats"))
	require.Equal(t, 0, countRows("container_stats"))
	require.Equal(t, 0, countRows("website_monitor_checks"))
	require.Equal(t, 0, countRows("alerts_history"))

	// 保留项：系统、用户、审计（1 条种子 + 端点写入 1 条）
	require.Equal(t, 1, countRows("systems"))
	audits, err := app.FindRecordsByFilter("operation_audit", "", "", -1, 0)
	require.NoError(t, err)
	require.Len(t, audits, 2)
	actions := map[string]bool{}
	for _, a := range audits {
		actions[a.GetString("action")] = true
	}
	require.True(t, actions["clear_monitoring_data"], "清理操作必须写入审计")
	require.True(t, actions["seed_probe"], "既有审计不得被清理")
}





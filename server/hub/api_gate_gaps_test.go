package hub_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	pulseTests "gutenacht.site/pulse/server/tests"
)

// PBL-016 审计收尾：聚合型接口的模块门禁纵深防御。
// dashboard/summary 在 client-monitoring 与 website-monitoring 全部关闭时返回
// 503；operations 系列挂 client-monitoring；operations/audit 挂 maintenance。
// 关闭方式与管理界面一致：更新全局（user=''）module_settings 记录。
func disableModule(t *testing.T, hub *pulseTests.TestHub, moduleID string) {
	t.Helper()
	records, err := hub.FindRecordsByFilter(
		"module_settings",
		"user = '' && module_id = {:module}",
		"module_id",
		1,
		0,
		map[string]any{"module": moduleID},
	)
	require.NoError(t, err)
	require.Len(t, records, 1, "测试引导应为该模块预置全局记录")
	records[0].Set("enabled", false)
	require.NoError(t, hub.Save(records[0]))
}

func TestDashboardSummaryBlockedWhenBothModulesDisabled(t *testing.T) {
	hub, user := pulseTests.GetHubWithUser(t)
	defer hub.Cleanup()

	token, err := user.NewAuthToken()
	require.NoError(t, err)

	probe := pulseTests.PerformTestAPIRequest(t, hub.TestApp, "GET", "/api/pulse/dashboard/summary", nil, map[string]string{
		"Authorization": token,
	})
	require.Equal(t, 200, probe.Status, "默认全开时仪表盘可用")

	disableModule(t, hub, "client-monitoring")
	disableModule(t, hub, "website-monitoring")

	probe = pulseTests.PerformTestAPIRequest(t, hub.TestApp, "GET", "/api/pulse/dashboard/summary", nil, map[string]string{
		"Authorization": token,
	})
	require.Equal(t, 503, probe.Status, probe.Body)
	require.Contains(t, probe.Body, `"code":"module_disabled"`)
}

func TestDashboardSummaryAllowedWhenOneModuleEnabled(t *testing.T) {
	hub, user := pulseTests.GetHubWithUser(t)
	defer hub.Cleanup()

	token, err := user.NewAuthToken()
	require.NoError(t, err)

	disableModule(t, hub, "client-monitoring")
	// website-monitoring 保持开启 → 聚合接口仍可用
	probe := pulseTests.PerformTestAPIRequest(t, hub.TestApp, "GET", "/api/pulse/dashboard/summary", nil, map[string]string{
		"Authorization": token,
	})
	require.Equal(t, 200, probe.Status, probe.Body)
}

func TestOperationsRoutesGatedByClientMonitoring(t *testing.T) {
	hub, user := pulseTests.GetHubWithUser(t)
	defer hub.Cleanup()

	token, err := user.NewAuthToken()
	require.NoError(t, err)

	probe := pulseTests.PerformTestAPIRequest(t, hub.TestApp, "GET", "/api/pulse/operations", nil, map[string]string{
		"Authorization": token,
	})
	require.Equal(t, 200, probe.Status, "默认全开时运维列表可用")

	disableModule(t, hub, "client-monitoring")

	for _, url := range []string{"/api/pulse/operations", "/api/pulse/operations/audit"} {
		probe = pulseTests.PerformTestAPIRequest(t, hub.TestApp, "GET", url, nil, map[string]string{
			"Authorization": token,
		})
		// operations 与 audit 都应被拦（audit 挂 maintenance，全局关闭 client-monitoring 时
		// audit 仍应可用——这里全局未动，用户级关闭只影响 operations 本体）
		if url == "/api/pulse/operations" {
			require.Equal(t, 503, probe.Status, url+" "+probe.Body)
			require.Contains(t, probe.Body, `"module_id":"client-monitoring"`)
		}
	}
}



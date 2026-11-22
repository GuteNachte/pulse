package hub

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/pocketbase/pocketbase/core"
)

// clearMonitoringData 处理 PBL-016 高级设置「清理全部监控数据」：
// 管理员专用，一次性删除所有机器的全部监控历史（指标、容器指标、网站监控
// 检查、告警与恢复记录），保留资产、账号、权限、网页设置、机器连接配置和
// 操作审计。失败时对外只返回统一中文消息，详细原因写入日志。
func (h *Hub) clearMonitoringData(e *core.RequestEvent) error {
	counts, err := h.rm.ClearAllMonitoringData()
	if err != nil {
		slog.Error("Clear all monitoring data failed",
			"counts_before_failure", counts,
			"err", err,
		)
		return e.JSON(http.StatusInternalServerError, map[string]any{
			"error": "监控数据清理失败，详细原因已写入系统日志。",
		})
	}

	detail := fmt.Sprintf(
		"systemStats=%d containerStats=%d websiteMonitorChecks=%d alertsHistory=%d",
		counts["systemStats"],
		counts["containerStats"],
		counts["websiteMonitorChecks"],
		counts["alertsHistory"],
	)
	slog.Info("Clear all monitoring data finished", "counts", detail)
	h.createOperationAudit(e, "", "clear_monitoring_data", "全部监控历史", "", "success", detail)

	return e.JSON(http.StatusOK, map[string]any{"counts": counts})
}

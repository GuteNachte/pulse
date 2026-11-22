// PBL-016 高级设置「清理全部监控数据」的纯逻辑（状态机与结果文案），
// 与 UI 组件分离便于测试。交互流程：
//   idle --start--> confirm --confirm--> running --complete--> done
//   confirm --cancel--> idle；running --fail--> error --retry--> idle
export type ClearMonitoringPhase = "idle" | "confirm" | "running" | "done" | "error"

export type ClearMonitoringAction = "start" | "confirm" | "cancel" | "complete" | "fail"

export function nextClearMonitoringPhase(
	phase: ClearMonitoringPhase,
	action: ClearMonitoringAction
): ClearMonitoringPhase {
	switch (action) {
		case "start":
			return phase === "idle" ? "confirm" : phase
		case "confirm":
			return phase === "confirm" ? "running" : phase
		case "cancel":
			return phase === "confirm" ? "idle" : phase
		case "complete":
			return phase === "running" ? "done" : phase
		case "fail":
			return phase === "running" ? "error" : phase
		default:
			return phase
	}
}

// 后端清理计数 key -> 中文类别名（与 Hub 端 monitorRetentionCollections 对应）。
export const clearMonitoringCountLabels: Record<string, string> = {
	systemStats: "系统指标",
	containerStats: "容器指标",
	websiteMonitorChecks: "网站监控检查记录",
	alertsHistory: "告警与恢复记录",
}

// 把后端返回的各类删除数量整理成中文展示行（0 条的类别也如实显示）。
export function formatClearMonitoringCounts(counts: Record<string, number>): string[] {
	const lines: string[] = []
	for (const [key, label] of Object.entries(clearMonitoringCountLabels)) {
		const value = counts[key]
		if (typeof value === "number") {
			lines.push(`${label}：${value} 条`)
		}
	}
	return lines
}

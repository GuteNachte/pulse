import assert from "node:assert/strict"
import { test } from "node:test"

import {
	clearMonitoringCountLabels,
	formatClearMonitoringCounts,
	nextClearMonitoringPhase,
} from "./clear-monitoring-data.ts"

test("清理状态机：完整流程 idle → confirm → running → done", () => {
	let phase = nextClearMonitoringPhase("idle", "start")
	assert.equal(phase, "confirm")
	phase = nextClearMonitoringPhase(phase, "confirm")
	assert.equal(phase, "running")
	phase = nextClearMonitoringPhase(phase, "complete")
	assert.equal(phase, "done")
})

test("清理状态机：确认页可取消回 idle", () => {
	const phase = nextClearMonitoringPhase("confirm", "cancel")
	assert.equal(phase, "idle")
})

test("清理状态机：失败进入 error 后可重试", () => {
	let phase = nextClearMonitoringPhase("running", "fail")
	assert.equal(phase, "error")
	phase = nextClearMonitoringPhase(phase, "start")
	// error 状态下重试应重新走确认，而不是直接执行
	assert.equal(phase, "error")
	phase = nextClearMonitoringPhase("idle", "start")
	assert.equal(phase, "confirm")
})

test("清理状态机：非法事件不改变当前状态", () => {
	assert.equal(nextClearMonitoringPhase("done", "confirm"), "done")
	assert.equal(nextClearMonitoringPhase("running", "cancel"), "running")
})

test("删除数量按类别输出中文行（0 条也如实显示）", () => {
	const lines = formatClearMonitoringCounts({
		systemStats: 3,
		containerStats: 0,
		websiteMonitorChecks: 12,
		alertsHistory: 7,
	})
	assert.deepEqual(lines, [
		"系统指标：3 条",
		"容器指标：0 条",
		"网站监控检查记录：12 条",
		"告警与恢复记录：7 条",
	])
})

test("类别名与后端清理集合一一对应", () => {
	assert.deepEqual(Object.keys(clearMonitoringCountLabels), [
		"systemStats",
		"containerStats",
		"websiteMonitorChecks",
		"alertsHistory",
	])
})

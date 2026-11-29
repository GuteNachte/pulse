import assert from "node:assert/strict"
import { test } from "node:test"
import { pulseModules } from "../modules/registry.ts"
import { demoModuleSettings } from "./fixture-monitoring.ts"

// 可选模块自 PBL-006 起默认关闭。演示站没有 Hub 迁移写入的固化记录，
// 必须在模拟数据里显式启用每一个可选模块，否则演示页面会显示“模块已关闭”
// （2026-11-26 梳理时发现：默认值变更后演示站端到端 11 项失败）。
test("演示数据显式启用注册表里的每一个可选模块", () => {
	const enabledIds = new Set(
		demoModuleSettings.filter((record) => !record.user && record.enabled).map((record) => record.module_id)
	)
	const optionalModules = pulseModules.filter((manifest) => !manifest.required)
	assert.ok(optionalModules.length > 0, "注册表应包含可选模块")
	for (const manifest of optionalModules) {
		assert.ok(enabledIds.has(manifest.id), `演示数据缺少可选模块的开启记录: ${manifest.id}`)
	}
})

test("演示数据的模块开关每个模块只有一条全局记录", () => {
	const moduleIds = demoModuleSettings.filter((record) => !record.user).map((record) => record.module_id)
	assert.equal(new Set(moduleIds).size, moduleIds.length)
})

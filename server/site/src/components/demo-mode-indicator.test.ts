import assert from "node:assert/strict"
import { demoCollections } from "../demo/fixture.ts"
import { demoModeIndicatorModel } from "../demo/mode.ts"

assert.equal(demoModeIndicatorModel.label, "公开演示")
assert.equal(demoModeIndicatorModel.repositoryUrl, "https://github.com/GuteNachte/pulse")
assert.equal(demoModeIndicatorModel.releaseUrl, "https://github.com/GuteNachte/pulse/releases/latest")

const requiredCollections = [
	"assets",
	"asset_interfaces",
	"asset_relations",
	"asset_locations",
	"asset_presence",
	"asset_maintenance",
	"asset_attachments",
	"asset_visuals",
	"asset_changes",
	"asset_enrichment_reports",
	"asset_enrichment_suggestions",
	"ai_tasks",
	"network_topology_layouts",
	"systems",
	"system_details",
	"system_stats",
	"containers",
	"container_stats",
	"smart_devices",
	"monitored_software",
	"monitored_services",
	"agent_releases",
	"alerts",
	"alerts_history",
	"website_monitors",
	"website_monitor_checks",
	"user_settings",
	"module_settings",
	"notification_failures",
	"notification_channel_health",
] as const

for (const name of requiredCollections) {
	assert.ok(name in demoCollections, `missing demo collection: ${name}`)
}

console.log("demo mode indicator contract passed")

import assert from "node:assert/strict"
import { demoAuthRecord, demoAuthToken, disableDemoRealtime, shouldUseRealtime } from "./auth.ts"

// 演示身份是管理员：需要看到编辑页与管理入口；所有写操作由写守卫与 MSW 405 双重拒绝
// （见 write-guard.test.ts 与 handlers.test.ts），管理员角色只影响可见性。
assert.equal(demoAuthRecord.role, "admin")
assert.equal(demoAuthRecord.email, "visitor@demo.example.com")
assert.equal(demoAuthRecord.id, "demo_user_00001")
assert.equal(demoAuthToken.split(".").length, 3)
assert.equal(shouldUseRealtime(true), false)
assert.equal(shouldUseRealtime(false), true)

let realtimeConnects = 0
const realtimeClient = {
	realtime: {
		subscribe: () => {
			realtimeConnects += 1
			return () => undefined
		},
		unsubscribe: () => undefined,
	},
}
disableDemoRealtime(realtimeClient as never)
const unsubscribe = await realtimeClient.realtime.subscribe()
await realtimeClient.realtime.unsubscribe()
await unsubscribe()
assert.equal(realtimeConnects, 0)

const payload = JSON.parse(Buffer.from(demoAuthToken.split(".")[1], "base64url").toString("utf8")) as {
	exp: number
}
assert.ok(payload.exp > Date.now() / 1000)

console.log("demo auth contract passed")

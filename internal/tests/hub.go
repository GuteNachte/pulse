//go:build testing

// Package tests provides helpers for testing the application.
package tests

import (
	"fmt"
	"runtime"
	"testing"
	"time"

	"gutenacht.site/pulse/internal/hub"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
	"github.com/stretchr/testify/assert"

	_ "github.com/pocketbase/pocketbase/migrations"
)

// TestHub is a wrapper hub instance used for testing.
type TestHub struct {
	core.App
	*tests.TestApp
	*hub.Hub
}

// NewTestHub creates and initializes a test application instance.
//
// It is the caller's responsibility to call app.Cleanup() when the app is no longer needed.
func NewTestHub(optTestDataDir ...string) (*TestHub, error) {
	var testDataDir string
	if len(optTestDataDir) > 0 {
		testDataDir = optTestDataDir[0]
	}

	return NewTestHubWithConfig(core.BaseAppConfig{
		DataDir:       testDataDir,
		EncryptionEnv: "pb_test_env",
	})
}

// NewTestHubWithConfig creates and initializes a test application instance
// from the provided config.
//
// If config.DataDir is not set it fallbacks to the default internal test data directory.
//
// config.DataDir is cloned for each new test application instance.
//
// It is the caller's responsibility to call app.Cleanup() when the app is no longer needed.
func NewTestHubWithConfig(config core.BaseAppConfig) (*TestHub, error) {
	testApp, err := tests.NewTestAppWithConfig(config)
	if err != nil {
		return nil, err
	}

	hub := hub.NewHub(testApp)

	// 测试环境模拟「存量安装」：所有可选模块显式开启（PBL-006 起默认值为关，
	// 真实存量安装由迁移固化现状，这里等价地显式写记录），个别用例自行关闭。
	if err := enableAllModulesForTests(testApp); err != nil {
		return nil, err
	}

	t := &TestHub{
		App:     testApp,
		TestApp: testApp,
		Hub:     hub,
	}

	return t, nil
}

// enableAllModulesForTests 为全部模块写入显式开启记录，让测试环境的模块门禁
// 与 PBL-006 之前的默认行为一致。
func enableAllModulesForTests(app core.App) error {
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
		record := core.NewRecord(collection)
		record.Set("user", "")
		record.Set("module_id", moduleID)
		record.Set("enabled", true)
		if err := app.Save(record); err != nil {
			return err
		}
	}
	return nil
}

// Helper function to create a test user for config tests
func CreateUser(app core.App, email string, password string) (*core.Record, error) {
	userCollection, err := app.FindCachedCollectionByNameOrId("users")
	if err != nil {
		return nil, err
	}

	user := core.NewRecord(userCollection)
	user.Set("email", email)
	user.Set("password", password)

	return user, app.Save(user)
}

// Helper function to create a test superuser for config tests
func CreateSuperuser(app core.App, email string, password string) (*core.Record, error) {
	superusersCollection, _ := app.FindCachedCollectionByNameOrId(core.CollectionNameSuperusers)
	superuser := core.NewRecord(superusersCollection)
	superuser.Set("email", email)
	superuser.Set("password", password)

	return superuser, app.Save(superuser)
}

func CreateUserWithRole(app core.App, email string, password string, roleName string) (*core.Record, error) {
	user, err := CreateUser(app, email, password)
	if err != nil {
		return nil, err
	}

	user.Set("role", roleName)
	return user, app.Save(user)
}

// Helper function to create a test record
func CreateRecord(app core.App, collectionName string, fields map[string]any) (*core.Record, error) {
	collection, err := app.FindCachedCollectionByNameOrId(collectionName)
	if err != nil {
		return nil, err
	}

	record := core.NewRecord(collection)
	record.Load(fields)

	return record, app.Save(record)
}

func ClearCollection(t testing.TB, app core.App, collectionName string) error {
	_, err := app.DB().NewQuery(fmt.Sprintf("DELETE from %s", collectionName)).Execute()
	recordCount, err := app.CountRecords(collectionName)
	assert.EqualValues(t, recordCount, 0, "should have 0 records after clearing")
	return err
}

func (h *TestHub) Cleanup() {
	h.GetAlertManager().Stop()
	for range 20 {
		h.GetSystemManager().RemoveAllSystems()
		if h.GetSystemManager().GetSystemCount() == 0 {
			runtime.Gosched()
			time.Sleep(10 * time.Millisecond)
			if h.GetSystemManager().GetSystemCount() == 0 {
				break
			}
		}
		runtime.Gosched()
		time.Sleep(25 * time.Millisecond)
	}
	h.TestApp.Cleanup()
}

func CreateSystems(app core.App, count int, userId string, status string) ([]*core.Record, error) {
	systems := make([]*core.Record, 0, count)
	for i := range count {
		system, err := CreateRecord(app, "systems", map[string]any{
			"name":  fmt.Sprintf("test-system-%d", i),
			"users": []string{userId},
		})
		if err != nil {
			return nil, err
		}
		system.Set("status", status)
		err = app.SaveNoValidate(system)
		if err != nil {
			return nil, err
		}
		systems = append(systems, system)
	}
	return systems, nil
}

// GetHubWithUser creates a test hub with a test user and user settings
func GetHubWithUser(t *testing.T) (*TestHub, *core.Record) {
	hub, err := NewTestHub(t.TempDir())
	assert.NoError(t, err)
	hub.StartHub()

	// Manually initialize the system manager to bind event hooks
	err = hub.GetSystemManager().Initialize()
	assert.NoError(t, err)

	// Create a test user
	user, err := CreateUser(hub, "test@example.com", "password")
	assert.NoError(t, err)

	// Create user settings for the test user (required for alert notifications)
	userSettingsData := map[string]any{
		"user":     user.Id,
		"settings": `{"emails":[test@example.com],"webhooks":[]}`,
	}
	_, err = CreateRecord(hub, "user_settings", userSettingsData)
	assert.NoError(t, err)

	return hub, user
}

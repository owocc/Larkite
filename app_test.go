package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestMain gives the platform the main thread under nsgo test -target.
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestLoginScreenAndTabs(t *testing.T) {
	app := nsgotest.Start(t, Root)

	// Brand title and OAuth login button should appear on initial screen
	app.Find("text:Larkite")
	app.Find("id:btn-oauth-login")

	// Pressing OAuth login without credentials should show validation error
	app.Press("id:btn-oauth-login")
	app.Find("text:请先输入 App ID 和 App Secret")

	// Switch to Tenant tab
	app.Press("text:自建应用")
	app.Find("id:btn-tenant-login")

	// Switch to Direct Token tab
	app.Press("text:Direct Token")
	app.Find("id:btn-direct-login")

	// Open Settings window button should be pressable and show renamed "应用凭证"
	app.Press("id:btn-open-settings")
	app.Find("id:nav-settings-credentials")
	app.Find("text:应用凭证")
	app.Press("id:nav-settings-credentials")
	app.Find("id:btn-add-credential")

	// Clicking "新增凭证" pushes onto the Settings stack router; top back button pops back step by step
	app.Press("id:btn-add-credential")
	app.Find("text:新增应用凭证")
	app.Find("id:btn-save-credential")
	app.Press("id:btn-settings-back")
	app.Find("id:btn-add-credential")
	app.Find("id:settings-dialog-title")
	app.Press("id:btn-settings-back")
	app.Find("id:nav-settings-credentials")

	// Navigate to Power Saving & Animations settings and toggle options
	app.Press("id:nav-settings-power-saving")
	app.Find("text:电池与动画")
	app.Find("id:switch-power-chat-animations")
	app.Find("id:switch-power-interface-animations")
	app.Press("id:switch-power-interface-animations")
	app.Press("id:btn-settings-back")
	app.Find("text:部分开启")
}

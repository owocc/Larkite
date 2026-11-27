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

	// Open Settings window button should be pressable
	app.Press("id:btn-open-settings")
}

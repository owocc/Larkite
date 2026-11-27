package services

import (
	"testing"

	"github.com/larkite/larkite/internal/models"
)

func TestUpdateNetworkConfig(t *testing.T) {
	c := NewFeishuClient()

	if err := c.UpdateNetworkConfig(models.NetworkConfig{ProxyMode: models.ProxyModeSystem, TimeoutSeconds: 15}); err != nil {
		t.Fatalf("ProxyModeSystem failed: %v", err)
	}
	if err := c.UpdateNetworkConfig(models.NetworkConfig{ProxyMode: models.ProxyModeNone, TimeoutSeconds: 10}); err != nil {
		t.Fatalf("ProxyModeNone failed: %v", err)
	}
	if err := c.UpdateNetworkConfig(models.NetworkConfig{ProxyMode: models.ProxyModeCustom, CustomProxyURL: "http://127.0.0.1:7890"}); err != nil {
		t.Fatalf("ProxyModeCustom valid failed: %v", err)
	}
	if err := c.UpdateNetworkConfig(models.NetworkConfig{ProxyMode: models.ProxyModeCustom, CustomProxyURL: ""}); err == nil {
		t.Fatalf("expected error for empty custom proxy URL")
	}
}

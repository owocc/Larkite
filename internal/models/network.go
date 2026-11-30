package models

import (
	"errors"
	"net/url"
	"strings"
)

// ProxyMode controls how FeishuClient routes HTTP traffic.
type ProxyMode string

const (
	ProxyModeSystem ProxyMode = "system"
	ProxyModeNone   ProxyMode = "none"
	ProxyModeCustom ProxyMode = "custom"
)

// NetworkConfig stores unified HTTP transport and proxy settings.
type NetworkConfig struct {
	ProxyMode      ProxyMode `json:"proxy_mode"`
	CustomProxyURL string    `json:"custom_proxy_url"`
	TimeoutSeconds int       `json:"timeout_seconds"`
}

func DefaultNetworkConfig() NetworkConfig {
	return NetworkConfig{
		ProxyMode:      ProxyModeSystem,
		TimeoutSeconds: 25,
	}
}

// ParseProxyURL validates and normalizes CustomProxyURL.
func (c NetworkConfig) ParseProxyURL() (*url.URL, error) {
	raw := strings.TrimSpace(c.CustomProxyURL)
	if raw == "" {
		return nil, errors.New("请输入自定义代理地址，例如 http://127.0.0.1:7890")
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return nil, errors.New("代理地址格式无效，请检查协议与端口")
	}
	return u, nil
}

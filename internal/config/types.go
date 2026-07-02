package config

import (
	"crypto/rand"
	"encoding/hex"
)

type Config struct {
	Port                      int                    `yaml:"port,omitempty"`
	SocksPort                 int                    `yaml:"socks-port,omitempty"`
	MixedPort                 int                    `yaml:"mixed-port,omitempty"`
	TProxyPort                int                    `yaml:"tproxy-port,omitempty"`
	AllowLan                  bool                   `yaml:"allow-lan"`
	Mode                      string                 `yaml:"mode"`
	LogLevel                  string                 `yaml:"log-level"`
	ExternalController        string                 `yaml:"external-controller,omitempty"`
	ExternalControllerSecret  string                 `yaml:"secret,omitempty"`
	Proxies                   []map[string]any       `yaml:"proxies"`
	ProxyGroups               []map[string]any       `yaml:"proxy-groups"`
	Rules                     []string               `yaml:"rules"`
	DNS                       map[string]any         `yaml:"dns,omitempty"`
	Experimental              map[string]any         `yaml:"experimental,omitempty"`
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func Default() *Config {
	return &Config{
		Port:                     7890,
		SocksPort:                7891,
		AllowLan:                 false,
		Mode:                     "Rule",
		LogLevel:                 "info",
		ExternalController:       "127.0.0.1:9090",
		ExternalControllerSecret: randomHex(16),
		Proxies:                  []map[string]any{},
		ProxyGroups:              defaultProxyGroups(),
		Rules:                    defaultRules(),
	}
}

func defaultProxyGroups() []map[string]any {
	return []map[string]any{
		{
			"name":     "Proxy",
			"type":     "select",
			"proxies":  []string{"DIRECT"},
			"url":      "http://www.gstatic.com/generate_204",
			"interval": 300,
		},
		{
			"name":    "Auto",
			"type":    "url-test",
			"proxies": []string{"DIRECT"},
			"url":     "http://www.gstatic.com/generate_204",
			"interval": 300,
			"tolerance": 50,
		},
		{
			"name":     "Fallback",
			"type":     "fallback",
			"proxies":  []string{"DIRECT"},
			"url":      "http://www.gstatic.com/generate_204",
			"interval": 300,
		},
	}
}

func defaultRules() []string {
	return []string{
		"MATCH,Proxy",
	}
}

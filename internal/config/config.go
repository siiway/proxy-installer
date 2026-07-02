package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/siiway/proxy-installer/internal/proxy"
	"gopkg.in/yaml.v3"
)

var (
	ConfigDir  string
	ConfigFile string
	ProxyFile  string
)

func init() {
	root := os.Getenv("PROXY_INSTALLER_ROOT")
	if root == "" {
		ConfigDir = "/etc/mihomo"
	} else {
		ConfigDir = root + "/etc/mihomo"
	}
	ConfigFile = ConfigDir + "/config.yaml"
	ProxyFile = ConfigDir + "/proxies.json"
}

func MarshalConfig(cfg *Config) ([]byte, error) {
	return yaml.Marshal(cfg)
}

func Generate(proxies []proxy.Proxy) ([]byte, error) {
	cfg := Default()
	for _, p := range proxies {
		cfg.Proxies = append(cfg.Proxies, p.ToMap())
	}
	cfg.ProxyGroups[0]["proxies"] = append(
		[]string{},
		proxyNames(proxies)...,
	)
	cfg.ProxyGroups[1]["proxies"] = append(
		[]string{},
		proxyNames(proxies)...,
	)
	cfg.ProxyGroups[2]["proxies"] = append(
		[]string{},
		proxyNames(proxies)...,
	)
	return yaml.Marshal(cfg)
}

func proxyNames(proxies []proxy.Proxy) []string {
	names := make([]string, 0, len(proxies))
	for _, p := range proxies {
		names = append(names, p.Name())
	}
	return names
}

func WriteConfig(data []byte) error {
	if err := os.MkdirAll(ConfigDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(ConfigFile, data, 0o600)
}

func ReadConfig() (*Config, error) {
	data, err := os.ReadFile(ConfigFile)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func ConfigExists() bool {
	_, err := os.Stat(ConfigFile)
	return err == nil
}

func BackupConfig() error {
	if !ConfigExists() {
		return nil
	}
	src := ConfigFile
	dst := fmt.Sprintf("%s.bak.%s", ConfigFile, time.Now().Format("20060102-150405"))
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o600)
}

func RestoreBackup() error {
	src := ConfigFile + ".bak"
	if _, err := os.Stat(src); err != nil {
		return err
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(ConfigFile, data, 0o644)
}

func ConfigDirExists() bool {
	info, err := os.Stat(ConfigDir)
	return err == nil && info.IsDir()
}

func RemoveConfigDir() error {
	return os.RemoveAll(ConfigDir)
}

func StoreProxies(proxies []proxy.Proxy) error {
	if err := os.MkdirAll(ConfigDir, 0o755); err != nil {
		return err
	}
	type proxyEntry struct {
		Protocol string `json:"protocol"`
		Name   string `json:"name"`
		Server string `json:"server"`
		Port   int    `json:"port"`
	}
	entries := make([]proxyEntry, 0, len(proxies))
	for _, p := range proxies {
		entries = append(entries, proxyEntry{
			Protocol: string(p.Protocol()),
			Name:   p.Name(),
			Server: p.Server(),
			Port:   p.Port(),
		})
	}
	data, err := yaml.Marshal(entries)
	if err != nil {
		return err
	}
	return os.WriteFile(ProxyFile, data, 0o644)
}

func LoadProxies() ([]map[string]any, error) {
	data, err := os.ReadFile(ProxyFile)
	if err != nil {
		return nil, err
	}
	var entries []map[string]any
	if err := yaml.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

func RemoveConfig() error {
	if err := os.Remove(ConfigFile); err != nil && !os.IsNotExist(err) {
		return err
	}
	return os.Remove(ProxyFile)
}

func ConfigDirPath() string {
	return ConfigDir
}

func MihomoBinaryPath() string {
	root := os.Getenv("PROXY_INSTALLER_ROOT")
	if root == "" {
		return "/usr/local/bin/mihomo"
	}
	return root + "/usr/local/bin/mihomo"
}

func ServiceUnitPath() string {
	root := os.Getenv("PROXY_INSTALLER_ROOT")
	if root == "" {
		return "/etc/systemd/system/mihomo.service"
	}
	return root + "/etc/systemd/system/mihomo.service"
}

func ServiceOpenRCPath() string {
	root := os.Getenv("PROXY_INSTALLER_ROOT")
	if root == "" {
		return "/etc/init.d/mihomo"
	}
	return root + "/etc/init.d/mihomo"
}

func LogFilePath() string {
	root := os.Getenv("PROXY_INSTALLER_ROOT")
	if root == "" {
		return "/var/log/mihomo.log"
	}
	return root + "/var/log/mihomo.log"
}

func MihomoWorkDir() string {
	return ConfigDir
}

func EnsureDir() error {
	return os.MkdirAll(ConfigDir, 0o755)
}

func WriteFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func ReadLocalFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

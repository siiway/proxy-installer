package config

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"gopkg.in/yaml.v3"
)

func FetchFromURL(url string) ([]byte, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("User-Agent", "proxy-installer/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("下载失败: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("下载失败: HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	return data, nil
}

func ImportConfig(data []byte) (*Config, error) {
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析 YAML 失败: %w", err)
	}
	if len(cfg.Proxies) == 0 && cfg.Mode == "" {
		return nil, fmt.Errorf("无效的配置文件: 缺少必要字段")
	}
	if cfg.Port == 0 && cfg.SocksPort == 0 {
		if mixed, ok := cfg.Experimental["mixed-port"]; !ok || mixed == 0 {
			return nil, fmt.Errorf("无效的配置文件: 未设置任何端口")
		}
	}
	return &cfg, nil
}

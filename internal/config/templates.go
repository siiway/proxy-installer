package config

type Template struct {
	Name        string
	Description string
	Config      *Config
}

func Templates() []*Template {
	return []*Template{
		socksTemplate(),
		lanShareTemplate(),
		transparentTemplate(),
		fullProxyTemplate(),
		mixedTemplate(),
	}
}

func socksTemplate() *Template {
	return &Template{
		Name:        "SOCKS5 代理",
		Description: "仅开启 SOCKS5 端口，适合桌面应用使用",
		Config: &Config{
			Port:               0,
			SocksPort:          1080,
			AllowLan:           false,
			Mode:               "Rule",
			LogLevel:           "info",
			ExternalController: "127.0.0.1:9090",
			Proxies:            []map[string]any{},
			ProxyGroups:        defaultProxyGroups(),
			Rules:              defaultRules(),
		},
	}
}

func lanShareTemplate() *Template {
	return &Template{
		Name:        "局域网共享",
		Description: "开启 allow-lan，允许局域网其他设备使用代理",
		Config: &Config{
			Port:               7890,
			SocksPort:          7891,
			AllowLan:           true,
			Mode:               "Rule",
			LogLevel:           "info",
			ExternalController: "0.0.0.0:9090",
			Proxies:            []map[string]any{},
			ProxyGroups:        defaultProxyGroups(),
			Rules:              defaultRules(),
		},
	}
}

func transparentTemplate() *Template {
	return &Template{
		Name:        "透明代理",
		Description: "适用于路由器/网关，使用 tproxy 进行透明代理",
		Config: &Config{
			Port:       0,
			SocksPort:  0,
			TProxyPort: 7456,
			Mode:       "Rule",
			LogLevel:   "info",
			AllowLan:   true,
			Proxies:    []map[string]any{},
			ProxyGroups: []map[string]any{
				{
					"name":     "Proxy",
					"type":     "select",
					"proxies":  []string{"DIRECT"},
					"url":      "http://www.gstatic.com/generate_204",
					"interval": 300,
				},
				{
					"name":      "Auto",
					"type":      "url-test",
					"proxies":   []string{"DIRECT"},
					"url":       "http://www.gstatic.com/generate_204",
					"interval":  300,
					"tolerance": 50,
				},
			},
			Rules: []string{
				"MATCH,Proxy",
			},
		},
	}
}

func fullProxyTemplate() *Template {
	return &Template{
		Name:        "科学上网",
		Description: "完整路由规则，含 GeoIP/geosite 分流",
		Config: &Config{
			Port:               7890,
			SocksPort:          7891,
			AllowLan:           false,
			Mode:               "Rule",
			LogLevel:           "info",
			ExternalController: "127.0.0.1:9090",
			Proxies:            []map[string]any{},
			ProxyGroups:        defaultProxyGroups(),
			Rules: []string{
				"GEOSITE,google,Proxy",
				"GEOSITE,youtube,Proxy",
				"GEOSITE,twitter,Proxy",
				"GEOSITE,telegram,Proxy",
				"GEOSITE,github,Proxy",
				"GEOSITE,netflix,Proxy",
				"GEOSITE,category-ads-all,REJECT",
				"GEOIP,CN,DIRECT",
				"MATCH,Proxy",
			},
			DNS: map[string]any{
				"enable":      true,
				"prefer-h3":   true,
				"ipv6":        true,
				"default-nameserver": []string{"223.5.5.5", "114.114.114.114"},
				"nameserver": []string{
					"https://doh.opendns.com/dns-query",
					"tls://dns.opendns.com",
				},
				"proxy-server-nameserver": []string{
					"https://doh.opendns.com/dns-query",
				},
				"nameserver-policy": map[string]any{
					"geosite:cn":          []string{"223.5.5.5", "114.114.114.114"},
					"geosite:google":      []string{"https://dns.google/dns-query"},
					"geosite:youtube":     []string{"https://dns.google/dns-query"},
					"geosite:telegram":    []string{"https://dns.google/dns-query"},
				},
			},
		},
	}
}

func mixedTemplate() *Template {
	return &Template{
		Name:        "混合代理",
		Description: "使用 mixed-port 统一端口，HTTP 和 SOCKS5 共用",
		Config: &Config{
			Port:               0,
			SocksPort:          0,
			MixedPort:          7890,
			AllowLan:           false,
			Mode:               "Rule",
			LogLevel:           "info",
			ExternalController: "127.0.0.1:9090",
			Proxies:            []map[string]any{},
			ProxyGroups:        defaultProxyGroups(),
			Rules:              defaultRules(),
		},
	}
}

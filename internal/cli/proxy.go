package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/siiway/proxy-installer/internal/config"
	"github.com/siiway/proxy-installer/internal/proxy"
	"github.com/AlecAivazis/survey/v2"
)

var proxyStore = filepath.Join(config.ConfigDir, "proxies.json")

func configProxyFlow() error {
	for {
		sel, err := menuSelect("代理配置", []string{
			"添加代理",
			"列出代理",
			"删除代理",
			"查看连接信息",
			"返回主菜单",
		})
		if err != nil {
			return err
		}

		switch sel {
		case "添加代理":
			if err := addProxyFlow(); err != nil {
				fmt.Printf("添加代理失败: %v\n", err)
			}
		case "列出代理":
			listProxies()
		case "删除代理":
			if err := removeProxyFlow(); err != nil {
				fmt.Printf("删除代理失败: %v\n", err)
			}
		case "查看连接信息":
			if err := showShareFlow(); err != nil {
				fmt.Printf("查看连接信息失败: %v\n", err)
			}
		case "返回主菜单":
			return nil
		}

		fmt.Println("\n按 Enter 键继续...")
		_, _ = fmt.Scanln()
	}
}

func addProxyFlow() error {
	protocols := []string{
		"VMess",
		"VLESS",
		"Trojan",
		"Shadowsocks",
		"SOCKS5",
		"HTTP",
		"AnyTLS",
		"Hysteria",
		"Hysteria2",
		"ShadowTLS",
		"TUIC",
		"WireGuard",
	}

	proto, err := menuSelect("选择协议类型:", protocols)
	if err != nil {
		return err
	}

	var p proxy.Proxy
	switch proto {
	case "VMess":
		p = proxy.NewVMess()
	case "VLESS":
		p = proxy.NewVLESS()
	case "Trojan":
		p = proxy.NewTrojan()
	case "Shadowsocks":
		p = proxy.NewShadowsocks()
	case "AnyTLS":
		p = proxy.NewAnyTLS()
	case "SOCKS5":
		p = proxy.NewSOCKS5()
	case "HTTP":
		p = proxy.NewHTTP()
	case "Hysteria":
		p = proxy.NewHysteria()
	case "Hysteria2":
		p = proxy.NewHysteria2()
	case "ShadowTLS":
		p = proxy.NewShadowTLS()
	case "TUIC":
		p = proxy.NewTUIC()
	case "WireGuard":
		p = proxy.NewWireGuard()
	default:
		return fmt.Errorf("未知协议: %s", proto)
	}

	qs := buildQuestions(p)
	if err := survey.Ask(qs, p); err != nil {
		return err
	}

	data, err := os.ReadFile(proxyStore)
	var proxies []map[string]any
	if err == nil {
		if err := json.Unmarshal(data, &proxies); err != nil {
			fmt.Printf("%s警告: proxies.json 解析失败 (%v)，将创建新列表%s\n", yellow, err, reset)
		}
	}
	if proxies == nil {
		proxies = []map[string]any{}
	}

	proxies = append(proxies, p.ToMap())

	out, _ := json.MarshalIndent(proxies, "", "  ")
	if err := os.MkdirAll(config.ConfigDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(proxyStore, out, 0o644); err != nil {
		return err
	}

	fmt.Printf("已添加 %s 代理: %s\n", proto, p.Name())
	return nil
}

func buildQuestions(p proxy.Proxy) []*survey.Question {
	detectedServer := autoDetectServer()
	detectedPort := randomPortStr()

	qs := []*survey.Question{
		{
			Name: "name",
			Prompt: &survey.Input{
				Message: "代理名称",
				Help:    "给这个代理起一个易记的名字",
			},
			Validate: survey.Required,
		},
		{
			Name: "server",
			Prompt: &survey.Input{
				Message: "服务器地址",
				Default: detectedServer,
			},
			Validate: survey.Required,
		},
		{
			Name: "port",
			Prompt: &survey.Input{
				Message: "端口",
				Default: detectedPort,
			},
			Validate: func(val any) error {
				s, ok := val.(string)
				if !ok || s == "" {
					return fmt.Errorf("端口不能为空")
				}
				n, err := strconv.Atoi(s)
				if err != nil || n < 1 || n > 65535 {
					return fmt.Errorf("端口必须在 1-65535 之间")
				}
				return nil
			},
		},
	}

	switch p.Protocol() {
	case proxy.ProtoVMess:
		qs = append(qs, vmessQuestions()...)
	case proxy.ProtoVLESS:
		qs = append(qs, vlessQuestions()...)
	case proxy.ProtoTrojan:
		qs = append(qs, trojanQuestions()...)
	case proxy.ProtoShadowsocks:
		qs = append(qs, shadowsocksQuestions()...)
	case proxy.ProtoSOCKS5:
		qs = append(qs, socks5Questions()...)
	case proxy.ProtoHTTP:
		qs = append(qs, httpQuestions()...)
	case proxy.ProtoAnyTLS:
		qs = append(qs, anytlsQuestions()...)
	case proxy.ProtoHysteria:
		qs = append(qs, hysteriaQuestions()...)
	case proxy.ProtoHysteria2:
		qs = append(qs, hysteria2Questions()...)
	case proxy.ProtoShadowTLS:
		qs = append(qs, shadowtlsQuestions()...)
	case proxy.ProtoTUIC:
		qs = append(qs, tuicQuestions()...)
	case proxy.ProtoWireGuard:
		qs = append(qs, wireguardQuestions()...)
	}

	return qs
}

func str(name, msg, def string, required bool) *survey.Question {
	q := &survey.Question{
		Name:   name,
		Prompt: &survey.Input{Message: msg, Default: def},
	}
	if required {
		q.Validate = survey.Required
	}
	return q
}

func sel(name, msg string, opts []string, def string) *survey.Question {
	return &survey.Question{
		Name:   name,
		Prompt: &survey.Select{Message: msg, Options: opts, Default: def},
	}
}

func confirm(name, msg string, def bool) *survey.Question {
	return &survey.Question{
		Name:   name,
		Prompt: &survey.Confirm{Message: msg, Default: def},
	}
}

func tlsFingerprint(name string) *survey.Question {
	return sel(name, "客户端指纹",
		[]string{"chrome", "firefox", "safari", "ios", "edge", "360", "qq", "random"},
		"chrome",
	)
}

var alpnOpts = []string{"h2", "http/1.1", "h2,http/1.1"}

func alpnQuestion(name string) *survey.Question {
	return &survey.Question{
		Name: name,
		Prompt: &survey.Select{
			Message: "ALPN",
			Options: alpnOpts,
			Default: "h2,http/1.1",
		},
	}
}

func vmessQuestions() []*survey.Question {
	return []*survey.Question{
		str("uuid", "UUID", "", true),
		str("alter_id", "AlterID", "0", false),
		sel("cipher", "加密方式",
			[]string{"auto", "aes-128-gcm", "chacha20-poly1305", "none"},
			"auto",
		),
		confirm("tls", "启用 TLS?", true),
		str("sni", "SNI (留空则使用服务器地址)", "", false),
		confirm("skip_cert", "跳过证书验证?", false),
		sel("network", "传输协议",
			[]string{"tcp", "ws", "grpc"},
			"tcp",
		),
		confirm("udp", "启用 UDP?", true),
		tlsFingerprint("client_fingerprint"),
		alpnQuestion("alpn"),
	}
}

func vlessQuestions() []*survey.Question {
	return []*survey.Question{
		str("uuid", "UUID", "", true),
		confirm("tls", "启用 TLS?", true),
		str("sni", "SNI (留空则使用服务器地址)", "", false),
		confirm("skip_cert", "跳过证书验证?", false),
		sel("network", "传输协议",
			[]string{"tcp", "ws", "grpc"},
			"tcp",
		),
		sel("flow", "Flow",
			[]string{"", "xtls-rprx-vision", "xtls-rprx-vision-udp443"},
			"",
		),
		confirm("udp", "启用 UDP?", true),
		tlsFingerprint("client_fingerprint"),
		alpnQuestion("alpn"),
	}
}

func trojanQuestions() []*survey.Question {
	return []*survey.Question{
		str("password", "密码", randomPassword(16), true),
		str("sni", "SNI (留空则使用服务器地址)", "", false),
		confirm("skip_cert", "跳过证书验证?", false),
		confirm("udp", "启用 UDP?", true),
		tlsFingerprint("client_fingerprint"),
		alpnQuestion("alpn"),
	}
}

func shadowsocksQuestions() []*survey.Question {
	return []*survey.Question{
		str("password", "密码", randomPassword(16), true),
		sel("cipher", "加密方式",
			[]string{
				"aes-256-gcm", "aes-128-gcm", "chacha20-poly1305",
				"xchacha20-poly1305", "none",
			},
			"aes-256-gcm",
		),
		confirm("udp", "启用 UDP?", true),
		str("plugin", "插件 (如 v2ray-plugin, 留空则不设置)", "", false),
		str("plugin_opts", "插件参数", "", false),
	}
}

func socks5Questions() []*survey.Question {
	return []*survey.Question{
		str("username", "用户名 (留空则不设置)", "", false),
		str("password", "密码 (留空则不设置)", "", false),
		confirm("udp", "启用 UDP?", true),
	}
}

func httpQuestions() []*survey.Question {
	return []*survey.Question{
		str("username", "用户名 (留空则不设置)", "", false),
		str("password", "密码 (留空则不设置)", "", false),
		confirm("tls", "启用 TLS?", false),
		str("sni", "SNI (留空则使用服务器地址)", "", false),
		confirm("skip_cert", "跳过证书验证?", false),
	}
}

func anytlsQuestions() []*survey.Question {
	return []*survey.Question{
		str("password", "密码", randomPassword(16), true),
		tlsFingerprint("client_fingerprint"),
		confirm("udp", "启用 UDP?", true),
		str("sni", "SNI (留空则使用服务器地址)", "", false),
		confirm("skip_cert", "跳过证书验证?", false),
		alpnQuestion("alpn"),
		str("idle_check", "空闲会话检查间隔 (秒)", "30", false),
		str("idle_timeout", "空闲会话超时 (秒)", "30", false),
		str("min_idle", "最小空闲会话数", "0", false),
	}
}

func hysteriaQuestions() []*survey.Question {
	return []*survey.Question{
		str("auth_str", "认证字符串", "", true),
		str("up_mbps", "上传带宽 (Mbps, 0=不限制)", "0", false),
		str("down_mbps", "下载带宽 (Mbps, 0=不限制)", "0", false),
		sel("hprotocol", "协议",
			[]string{"udp", "faketcp", "wechat-video"},
			"udp",
		),
		str("sni", "SNI (留空则不设置)", "", false),
		confirm("skip_cert", "跳过证书验证?", false),
		str("obfs", "混淆密码 (留空则不设置)", "", false),
		str("port_param", "端口参数 (port-param)", "", false),
	}
}

func hysteria2Questions() []*survey.Question {
	return []*survey.Question{
		str("password", "密码", randomPassword(16), true),
		str("up_mbps", "上传带宽 (Mbps, 0=不限制)", "0", false),
		str("down_mbps", "下载带宽 (Mbps, 0=不限制)", "0", false),
		str("sni", "SNI (留空则使用服务器地址)", "", false),
		confirm("skip_cert", "跳过证书验证?", false),
		str("port_param", "端口参数 (port-param)", "", false),
		str("obfs", "混淆类型 (salamander, 留空则不设置)", "", false),
		str("obfs_password", "混淆密码", "", false),
		alpnQuestion("alpn"),
		tlsFingerprint("client_fingerprint"),
	}
}

func shadowtlsQuestions() []*survey.Question {
	return []*survey.Question{
		str("password", "密码", randomPassword(16), false),
		sel("version", "ShadowTLS 版本",
			[]string{"1", "2", "3"},
			"3",
		),
		str("sni", "SNI (留空则不设置)", "", false),
		confirm("skip_cert", "跳过证书验证?", false),
		str("port_param", "端口参数 (port-param)", "", false),
		str("fill", "填充数据 (留空则不设置)", "", false),
	}
}

func tuicQuestions() []*survey.Question {
	return []*survey.Question{
		str("uuid", "UUID", "", true),
		str("password", "密码", "", false),
		str("sni", "SNI (留空则使用服务器地址)", "", false),
		confirm("skip_cert", "跳过证书验证?", false),
		str("heartbeat", "心跳间隔 (秒)", "3", false),
		sel("congestion", "拥塞控制",
			[]string{"bbr", "cubic", "new_reno"},
			"bbr",
		),
		confirm("udp_relay", "启用 UDP 中继?", true),
		alpnQuestion("alpn"),
		tlsFingerprint("client_fingerprint"),
	}
}

func wireguardQuestions() []*survey.Question {
	return []*survey.Question{
		str("private_key", "私钥 (PrivateKey)", "", true),
		str("public_key", "对端公钥 (PublicKey)", "", true),
		str("preshared_key", "预共享密钥 (PresharedKey, 留空则不设置)", "", false),
		str("local_address", "本地地址 (如 10.0.0.2/24)", "", false),
		str("dns", "DNS 服务器", "", false),
		str("mtu", "MTU", "1420", false),
		str("allowed_ips", "允许的 IP 段 (逗号分隔)", "", false),
		confirm("udp", "启用 UDP?", true),
	}
}

func listProxies() {
	data, err := os.ReadFile(proxyStore)
	if err != nil {
		fmt.Println(dim + "暂无代理配置" + reset)
		return
	}
	var proxies []map[string]any
	if err := json.Unmarshal(data, &proxies); err != nil {
		fmt.Printf("%s解析代理文件失败: %v%s\n", red, err, reset)
		return
	}
	if len(proxies) == 0 {
		fmt.Println(dim + "暂无代理配置" + reset)
		return
	}

	section("已配置的代理 (" + cyan + fmt.Sprintf("%d", len(proxies)) + reset + ")")
	for i, p := range proxies {
		name, _ := p["name"].(string)
		ptype, _ := p["type"].(string)
		server, _ := p["server"].(string)
		port, _ := p["port"].(float64)
		fmt.Printf("  %s%2d%s %s %s %s:%d\n",
			bold, i+1, reset,
			protocolColor(ptype),
			name,
			server, int(port))
	}
	fmt.Println()
}

func loadProxies() ([]map[string]any, error) {
	data, err := os.ReadFile(proxyStore)
	if err != nil {
		return nil, nil
	}
	var proxies []map[string]any
	if err := json.Unmarshal(data, &proxies); err != nil {
		return nil, err
	}
	return proxies, nil
}

func selectProxy(msg string, proxies []map[string]any) (int, map[string]any, bool) {
	for i, p := range proxies {
		name, _ := p["name"].(string)
		ptype, _ := p["type"].(string)
		server, _ := p["server"].(string)
		port, _ := p["port"].(float64)
		fmt.Printf("  %s%2d%s %s %s %s:%d\n",
			bold, i+1, reset,
			protocolColor(ptype),
			name,
			server, int(port))
	}

	var idx int
	prompt := &survey.Input{
		Message: msg,
		Help:    "输入序号后按 Enter 确认, 输入 0 或直接按 Enter 取消",
	}
	if err := survey.AskOne(prompt, &idx, survey.WithValidator(func(val any) error {
		v, ok := val.(int)
		if !ok || v < 0 || v > len(proxies) {
			return fmt.Errorf("请输入 1-%d 之间的序号, 0 取消", len(proxies))
		}
		return nil
	})); err != nil {
		return -1, nil, false
	}
	if idx == 0 {
		return -1, nil, false
	}
	return idx - 1, proxies[idx-1], true
}

func removeProxyFlow() error {
	proxies, err := loadProxies()
	if err != nil {
		return err
	}
	if len(proxies) == 0 {
		fmt.Println(dim + "暂无代理配置" + reset)
		return nil
	}

	section("删除代理")
	idx, _, ok := selectProxy("选择要删除的代理 (输入序号/方向键):", proxies)
	if !ok {
		return nil
	}

	proxies = append(proxies[:idx], proxies[idx+1:]...)

	out, _ := json.MarshalIndent(proxies, "", "  ")
	if err := os.WriteFile(proxyStore, out, 0o644); err != nil {
		return err
	}

	fmt.Printf("%s✔%s 代理已删除\n", green, reset)
	return nil
}

type configProxy struct {
	proxy.Base
	Proto proxy.Protocol
	Raw   map[string]any
}

func (c *configProxy) Protocol() proxy.Protocol { return c.Proto }

func (c *configProxy) ToMap() map[string]any {
	if c.Raw != nil {
		return c.Raw
	}
	return map[string]any{
		"name":   c.Name(),
		"type":   string(c.Proto),
		"server": c.Server(),
		"port":   c.Port(),
	}
}

func generateConfigFlow() error {
	data, err := os.ReadFile(proxyStore)
	if err != nil {
		fmt.Println(red + "暂无代理配置，请先添加代理" + reset)
		return nil
	}
	var rawProxies []map[string]any
	if err := json.Unmarshal(data, &rawProxies); err != nil {
		return err
	}
	if len(rawProxies) == 0 {
		fmt.Println(red + "暂无代理配置，请先添加代理" + reset)
		return nil
	}

	proxies := make([]proxy.Proxy, 0, len(rawProxies))
	for _, r := range rawProxies {
		p := &configProxy{
			Raw: r,
		}
		p.PName, _ = r["name"].(string)
		p.PServer, _ = r["server"].(string)
		port, _ := r["port"].(float64)
		p.PPort = int(port)
		protoStr, _ := r["type"].(string)
		p.Proto = proxy.Protocol(protoStr)
		proxies = append(proxies, p)
	}

	cfgData, err := config.Generate(proxies)
	if err != nil {
		return err
	}

	if err := config.WriteConfig(cfgData); err != nil {
		return err
	}

	fmt.Printf("%s✔%s 配置文件已生成: %s%s%s\n", green, reset, cyan, config.ConfigFile, reset)
	return nil
}

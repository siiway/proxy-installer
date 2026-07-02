package links

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

type Info struct {
	Name     string
	Protocol string
	Share    string
	Clash    string
}

func Generate(raw map[string]any) Info {
	name, _ := raw["name"].(string)
	proto, _ := raw["type"].(string)
	server, _ := raw["server"].(string)
	port := int(getFloat(raw, "port"))

	var share, clash string

	switch proto {
	case "vmess":
		share = vmessShare(raw)
		clash = clashEntry(raw, "vmess", server, port)
	case "vless":
		share = vlessShare(raw)
		clash = clashEntry(raw, "vless", server, port)
	case "trojan":
		share = trojanShare(raw)
		clash = clashEntry(raw, "trojan", server, port)
	case "shadowsocks":
		share = shadowsocksShare(raw)
		clash = clashEntry(raw, "shadowsocks", server, port)
	case "socks5":
		share = socks5Share(raw)
		clash = fmt.Sprintf("  - socks5://%s:%d", server, port)
	case "http":
		share = httpShare(raw)
		clash = fmt.Sprintf("  - http://%s:%d", server, port)
	case "hysteria2":
		share = hysteria2Share(raw)
		clash = clashEntry(raw, "hysteria2", server, port)
	case "hysteria":
		share = hysteriaShare(raw)
		clash = clashEntry(raw, "hysteria", server, port)
	case "tuic":
		share = tuicShare(raw)
		clash = clashEntry(raw, "tuic", server, port)
	case "wireguard":
		share = wireguardShare(raw)
		clash = clashEntry(raw, "wireguard", server, port)
	case "anytls":
		share = anytlsShare(raw)
		clash = clashEntry(raw, "anytls", server, port)
	case "shadowtls":
		share = shadowtlsShare(raw)
		clash = clashEntry(raw, "shadowtls", server, port)
	default:
		share = fmt.Sprintf("协议 %s 暂不支持生成分享链接", proto)
		pairs := flatten(raw)
		clash = fmt.Sprintf("  - type: %s\n%s", proto, pairs)
	}

	return Info{
		Name:     name,
		Protocol: proto,
		Share:    share,
		Clash:    clash,
	}
}

func getString(raw map[string]any, key string) string {
	v, _ := raw[key].(string)
	return v
}

func getFloat(raw map[string]any, key string) float64 {
	v, _ := raw[key].(float64)
	return v
}

func getBool(raw map[string]any, key string) bool {
	v, _ := raw[key].(bool)
	return v
}

func getStringSlice(raw map[string]any, key string) []string {
	v, ok := raw[key]
	if !ok {
		return nil
	}
	switch arr := v.(type) {
	case []any:
		out := make([]string, 0, len(arr))
		for _, item := range arr {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case []string:
		return arr
	default:
		return nil
	}
}

func flatten(raw map[string]any) string {
	var parts []string
	for k, v := range raw {
		parts = append(parts, fmt.Sprintf("    %s: %v", k, v))
	}
	return strings.Join(parts, "\n")
}

// vmessShare generates vmess:// link
func vmessShare(raw map[string]any) string {
	vmess := map[string]string{
		"v":   "2",
		"ps":  getString(raw, "name"),
		"add": getString(raw, "server"),
		"port": strconv.Itoa(int(getFloat(raw, "port"))),
		"id":  getString(raw, "uuid"),
		"aid": strconv.Itoa(int(getFloat(raw, "alterId"))),
	}

	if c := getString(raw, "cipher"); c != "" {
		vmess["scy"] = c
	} else {
		vmess["scy"] = "auto"
	}

	if n := getString(raw, "network"); n != "" {
		vmess["net"] = n
	} else {
		vmess["net"] = "tcp"
	}

	vmess["type"] = "none"

	if getBool(raw, "tls") {
		vmess["tls"] = "tls"
	}
	if s := getString(raw, "sni"); s != "" {
		vmess["sni"] = s
	}
	if fp := getString(raw, "client-fingerprint"); fp != "" {
		vmess["fp"] = fp
	}
	if alpn := getStringSlice(raw, "alpn"); len(alpn) > 0 {
		vmess["alpn"] = strings.Join(alpn, ",")
	}

	b, _ := json.Marshal(vmess)
	return "vmess://" + base64.StdEncoding.EncodeToString(b)
}

// vlessShare generates vless:// link
func vlessShare(raw map[string]any) string {
	uid := getString(raw, "uuid")
	server := getString(raw, "server")
	port := int(getFloat(raw, "port"))
	net := getString(raw, "network")
	if net == "" {
		net = "tcp"
	}

	params := url.Values{}
	params.Set("type", net)
	params.Set("encryption", "none")

	if getBool(raw, "tls") {
		params.Set("security", "tls")
	} else {
		params.Set("security", "none")
	}
	if f := getString(raw, "flow"); f != "" {
		params.Set("flow", f)
	}
	if s := getString(raw, "sni"); s != "" {
		params.Set("sni", s)
	}
	if fp := getString(raw, "client-fingerprint"); fp != "" {
		params.Set("fp", fp)
	}
	if alpn := getStringSlice(raw, "alpn"); len(alpn) > 0 {
		params.Set("alpn", strings.Join(alpn, ","))
	}
	if getBool(raw, "skip-cert-verify") {
		params.Set("allowInsecure", "1")
	}

	name := getString(raw, "name")
	u := url.URL{
		Scheme:   "vless",
		User:     url.User(uid),
		Host:     fmt.Sprintf("%s:%d", server, port),
		RawQuery: params.Encode(),
		Fragment: name,
	}
	return u.String()
}

// trojanShare generates trojan:// link
func trojanShare(raw map[string]any) string {
	pw := getString(raw, "password")
	server := getString(raw, "server")
	port := int(getFloat(raw, "port"))

	params := url.Values{}
	if s := getString(raw, "sni"); s != "" {
		params.Set("sni", s)
	} else {
		params.Set("sni", server)
	}
	if fp := getString(raw, "client-fingerprint"); fp != "" {
		params.Set("fp", fp)
	}
	if alpn := getStringSlice(raw, "alpn"); len(alpn) > 0 {
		params.Set("alpn", strings.Join(alpn, ","))
	}
	if getBool(raw, "skip-cert-verify") {
		params.Set("allowInsecure", "1")
	}

	u := url.URL{
		Scheme:   "trojan",
		User:     url.User(pw),
		Host:     fmt.Sprintf("%s:%d", server, port),
		RawQuery: params.Encode(),
		Fragment: getString(raw, "name"),
	}
	return u.String()
}

// shadowsocksShare generates ss:// link
func shadowsocksShare(raw map[string]any) string {
	method := getString(raw, "cipher")
	pw := getString(raw, "password")
	if method == "" {
		method = "aes-256-gcm"
	}

	spw := base64.RawURLEncoding.EncodeToString([]byte(method + ":" + pw))

	server := getString(raw, "server")
	port := int(getFloat(raw, "port"))
	name := getString(raw, "name")

	plugin := getString(raw, "plugin")
	pluginOpts := getString(raw, "plugin-opts")

	var frag string
	if plugin != "" {
		frag = fmt.Sprintf("?plugin=%s", url.QueryEscape(plugin+";"+pluginOpts))
	}

	u := url.URL{
		Scheme:   "ss",
		Opaque:   fmt.Sprintf("%s@%s:%d", spw, server, port),
		Fragment: name,
	}

	link := u.String()
	if frag != "" {
		link += frag
	}
	return link
}

// socks5Share generates a simple socks5:// URL
func socks5Share(raw map[string]any) string {
	server := getString(raw, "server")
	port := int(getFloat(raw, "port"))
	user := getString(raw, "username")
	pw := getString(raw, "password")

	u := url.URL{
		Scheme:   "socks5",
		Host:     fmt.Sprintf("%s:%d", server, port),
		Fragment: getString(raw, "name"),
	}
	if user != "" {
		if pw != "" {
			u.User = url.UserPassword(user, pw)
		} else {
			u.User = url.User(user)
		}
	}
	return u.String()
}

// httpShare generates a simple http:// URL
func httpShare(raw map[string]any) string {
	server := getString(raw, "server")
	port := int(getFloat(raw, "port"))
	user := getString(raw, "username")
	pw := getString(raw, "password")

	u := url.URL{
		Scheme:   "http",
		Host:     fmt.Sprintf("%s:%d", server, port),
		Fragment: getString(raw, "name"),
	}
	if user != "" {
		if pw != "" {
			u.User = url.UserPassword(user, pw)
		} else {
			u.User = url.User(user)
		}
	}
	return u.String()
}

// hysteria2Share generates hysteria2:// link
func hysteria2Share(raw map[string]any) string {
	pw := getString(raw, "password")
	server := getString(raw, "server")
	port := int(getFloat(raw, "port"))

	params := url.Values{}
	if s := getString(raw, "sni"); s != "" {
		params.Set("sni", s)
	}
	if getBool(raw, "skip-cert-verify") {
		params.Set("insecure", "1")
	}
	if o := getString(raw, "obfs"); o != "" {
		params.Set("obfs", o)
	}
	if op := getString(raw, "obfs-password"); op != "" {
		params.Set("obfs-password", op)
	}
	if up := int(getFloat(raw, "up")); up > 0 {
		params.Set("up", strconv.Itoa(up))
	}
	if down := int(getFloat(raw, "down")); down > 0 {
		params.Set("down", strconv.Itoa(down))
	}

	u := url.URL{
		Scheme:   "hysteria2",
		User:     url.User(pw),
		Host:     fmt.Sprintf("%s:%d", server, port),
		RawQuery: params.Encode(),
		Fragment: getString(raw, "name"),
	}
	return u.String()
}

// hysteriaShare generates hy:// link (v1)
func hysteriaShare(raw map[string]any) string {
	server := getString(raw, "server")
	port := int(getFloat(raw, "port"))

	params := url.Values{}
	if a := getString(raw, "auth-str"); a != "" {
		params.Set("auth", a)
	}
	if up := int(getFloat(raw, "up")); up > 0 {
		params.Set("upmbps", strconv.Itoa(up))
	}
	if down := int(getFloat(raw, "down")); down > 0 {
		params.Set("downmbps", strconv.Itoa(down))
	}
	if s := getString(raw, "sni"); s != "" {
		params.Set("sni", s)
	}
	if getBool(raw, "skip-cert-verify") {
		params.Set("insecure", "1")
	}
	if o := getString(raw, "obfs"); o != "" {
		params.Set("obfs", o)
	}
	if p := getString(raw, "protocol"); p != "" {
		params.Set("protocol", p)
	}

	u := url.URL{
		Scheme:   "hy",
		Host:     fmt.Sprintf("%s:%d", server, port),
		RawQuery: params.Encode(),
		Fragment: getString(raw, "name"),
	}
	return u.String()
}

// tuicShare generates tuic:// link
func tuicShare(raw map[string]any) string {
	uid := getString(raw, "uuid")
	pw := getString(raw, "password")
	server := getString(raw, "server")
	port := int(getFloat(raw, "port"))

	var userStr string
	if pw != "" {
		userStr = fmt.Sprintf("%s:%s", uid, pw)
	} else {
		userStr = uid
	}

	params := url.Values{}
	if s := getString(raw, "sni"); s != "" {
		params.Set("sni", s)
	}
	if getBool(raw, "skip-cert-verify") {
		params.Set("allow_insecure", "1")
	}
	if c := getString(raw, "congestion"); c != "" {
		params.Set("congestion_control", c)
	}
	if alpn := getString(raw, "alpn"); alpn != "" {
		params.Set("alpn", alpn)
	}

	u := url.URL{
		Scheme:   "tuic",
		User:     url.User(userStr),
		Host:     fmt.Sprintf("%s:%d", server, port),
		RawQuery: params.Encode(),
		Fragment: getString(raw, "name"),
	}
	return u.String()
}

// wireguardShare generates a wireguard:// link
func wireguardShare(raw map[string]any) string {
	server := getString(raw, "server")
	port := int(getFloat(raw, "port"))
	pk := getString(raw, "public-key")
	laddr := getString(raw, "local-address")

	var b strings.Builder
	b.WriteString("wireguard://")
	b.WriteString(server)
	b.WriteString(":")
	b.WriteString(strconv.Itoa(port))
	params := url.Values{}
	if pk != "" {
		params.Set("public-key", pk)
	}
	if laddr != "" {
		params.Set("local-address", laddr)
	}
	if mtu := int(getFloat(raw, "mtu")); mtu > 0 {
		params.Set("mtu", strconv.Itoa(mtu))
	}
	if p := params.Encode(); p != "" {
		b.WriteString("?")
		b.WriteString(p)
	}
	b.WriteString("#")
	b.WriteString(getString(raw, "name"))
	return b.String()
}

// anytlsShare generates a simple anytls:// link
func anytlsShare(raw map[string]any) string {
	server := getString(raw, "server")
	port := int(getFloat(raw, "port"))
	pw := getString(raw, "password")

	u := url.URL{
		Scheme:   "anytls",
		User:     url.User(pw),
		Host:     fmt.Sprintf("%s:%d", server, port),
		Fragment: getString(raw, "name"),
	}
	return u.String()
}

// shadowtlsShare generates a simple shadowtls:// link
func shadowtlsShare(raw map[string]any) string {
	server := getString(raw, "server")
	port := int(getFloat(raw, "port"))
	pw := getString(raw, "password")

	params := url.Values{}
	params.Set("version", strconv.Itoa(int(getFloat(raw, "version"))))
	if s := getString(raw, "sni"); s != "" {
		params.Set("sni", s)
	}

	u := url.URL{
		Scheme:   "shadowtls",
		User:     url.User(pw),
		Host:     fmt.Sprintf("%s:%d", server, port),
		RawQuery: params.Encode(),
		Fragment: getString(raw, "name"),
	}
	return u.String()
}

// clashEntry generates a clash/mihomo YAML proxy entry
func clashEntry(raw map[string]any, typ string, server string, port int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "  - name: %s\n", getString(raw, "name"))
	fmt.Fprintf(&b, "    type: %s\n", typ)
	fmt.Fprintf(&b, "    server: %s\n", server)
	fmt.Fprintf(&b, "    port: %d\n", port)

	switch typ {
	case "vmess":
		fmt.Fprintf(&b, "    uuid: %s\n", getString(raw, "uuid"))
		fmt.Fprintf(&b, "    alterId: %d\n", int(getFloat(raw, "alterId")))
		fmt.Fprintf(&b, "    cipher: %s\n", getString(raw, "cipher"))
		if n := getString(raw, "network"); n != "" {
			fmt.Fprintf(&b, "    network: %s\n", n)
		}
		writeTLSEntry(&b, raw)
	case "vless":
		fmt.Fprintf(&b, "    uuid: %s\n", getString(raw, "uuid"))
		if n := getString(raw, "network"); n != "" {
			fmt.Fprintf(&b, "    network: %s\n", n)
		}
		if f := getString(raw, "flow"); f != "" {
			fmt.Fprintf(&b, "    flow: %s\n", f)
		}
		writeTLSEntry(&b, raw)
	case "trojan":
		fmt.Fprintf(&b, "    password: %s\n", getString(raw, "password"))
		writeTLSEntry(&b, raw)
	case "shadowsocks":
		fmt.Fprintf(&b, "    password: %s\n", getString(raw, "password"))
		fmt.Fprintf(&b, "    cipher: %s\n", getString(raw, "cipher"))
		if p := getString(raw, "plugin"); p != "" {
			fmt.Fprintf(&b, "    plugin: %s\n", p)
			if po := getString(raw, "plugin-opts"); po != "" {
				fmt.Fprintf(&b, "    plugin-opts: %s\n", po)
			}
		}
	case "hysteria2":
		fmt.Fprintf(&b, "    password: %s\n", getString(raw, "password"))
		if up := int(getFloat(raw, "up")); up > 0 {
			fmt.Fprintf(&b, "    up: %d\n", up)
		}
		if down := int(getFloat(raw, "down")); down > 0 {
			fmt.Fprintf(&b, "    down: %d\n", down)
		}
		writeTLSEntry(&b, raw)
		if o := getString(raw, "obfs"); o != "" {
			fmt.Fprintf(&b, "    obfs: %s\n", o)
			if op := getString(raw, "obfs-password"); op != "" {
				fmt.Fprintf(&b, "    obfs-password: %s\n", op)
			}
		}
	case "hysteria":
		fmt.Fprintf(&b, "    auth-str: %s\n", getString(raw, "auth-str"))
		if up := int(getFloat(raw, "up")); up > 0 {
			fmt.Fprintf(&b, "    up: %d\n", up)
		}
		if down := int(getFloat(raw, "down")); down > 0 {
			fmt.Fprintf(&b, "    down: %d\n", down)
		}
		fmt.Fprintf(&b, "    protocol: %s\n", getString(raw, "protocol"))
		writeTLSEntry(&b, raw)
	case "tuic":
		fmt.Fprintf(&b, "    uuid: %s\n", getString(raw, "uuid"))
		if pw := getString(raw, "password"); pw != "" {
			fmt.Fprintf(&b, "    password: %s\n", pw)
		}
		writeTLSEntry(&b, raw)
	case "wireguard":
		fmt.Fprintf(&b, "    private-key: %s\n", getString(raw, "private-key"))
		fmt.Fprintf(&b, "    public-key: %s\n", getString(raw, "public-key"))
		if ps := getString(raw, "preshared-key"); ps != "" {
			fmt.Fprintf(&b, "    preshared-key: %s\n", ps)
		}
		if la := getString(raw, "local-address"); la != "" {
			fmt.Fprintf(&b, "    local-address: %s\n", la)
		}
		if dns := getString(raw, "dns"); dns != "" {
			fmt.Fprintf(&b, "    dns:\n")
			fmt.Fprintf(&b, "      - %s\n", dns)
		}
		if mtu := int(getFloat(raw, "mtu")); mtu > 0 {
			fmt.Fprintf(&b, "    mtu: %d\n", mtu)
		}
		if ips := getString(raw, "allowed-ips"); ips != "" {
			fmt.Fprint(&b, "    allowed-ips:\n")
			for _, ip := range strings.Split(ips, ",") {
				ip = strings.TrimSpace(ip)
				if ip != "" {
					fmt.Fprintf(&b, "      - %s\n", ip)
				}
			}
		}
	case "anytls":
		fmt.Fprintf(&b, "    password: %s\n", getString(raw, "password"))
		writeTLSEntry(&b, raw)
		if ic := int(getFloat(raw, "idle-session-check-interval")); ic > 0 {
			fmt.Fprintf(&b, "    idle-session-check-interval: %d\n", ic)
		}
		if it := int(getFloat(raw, "idle-session-timeout")); it > 0 {
			fmt.Fprintf(&b, "    idle-session-timeout: %d\n", it)
		}
	case "shadowtls":
		fmt.Fprintf(&b, "    password: %s\n", getString(raw, "password"))
		fmt.Fprintf(&b, "    version: %d\n", int(getFloat(raw, "version")))
		if s := getString(raw, "sni"); s != "" {
			fmt.Fprintf(&b, "    sni: %s\n", s)
		}
		writeTLSEntry(&b, raw)
	}

	return b.String()
}

func writeTLSEntry(b *strings.Builder, raw map[string]any) {
	if !getBool(raw, "tls") {
		return
	}
	fmt.Fprint(b, "    tls: true\n")
	if sni := getString(raw, "sni"); sni != "" {
		fmt.Fprintf(b, "    sni: %s\n", sni)
	}
	if getBool(raw, "skip-cert-verify") {
		fmt.Fprint(b, "    skip-cert-verify: true\n")
	}
	if fp := getString(raw, "client-fingerprint"); fp != "" {
		fmt.Fprintf(b, "    client-fingerprint: %s\n", fp)
	}
	if alpn := getStringSlice(raw, "alpn"); len(alpn) > 0 {
		fmt.Fprint(b, "    alpn:\n")
		for _, v := range alpn {
			fmt.Fprintf(b, "      - %s\n", v)
		}
	}
}

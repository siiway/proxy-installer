package proxy

import "strings"

type Protocol string

const (
	ProtoVMess       Protocol = "vmess"
	ProtoVLESS       Protocol = "vless"
	ProtoTrojan      Protocol = "trojan"
	ProtoShadowsocks Protocol = "shadowsocks"
	ProtoHysteria2   Protocol = "hysteria2"
	ProtoTUIC        Protocol = "tuic"
	ProtoSOCKS5      Protocol = "socks5"
	ProtoHTTP        Protocol = "http"
	ProtoHysteria    Protocol = "hysteria"
	ProtoShadowTLS   Protocol = "shadowtls"
	ProtoWireGuard   Protocol = "wireguard"
	ProtoAnyTLS      Protocol = "anytls"
)

type Proxy interface {
	Protocol() Protocol
	Name() string
	Server() string
	Port() int
	ToMap() map[string]any
}

type Base struct {
	PName   string `survey:"name"`
	PServer string `survey:"server"`
	PPort   int    `survey:"port"`
}

func (b *Base) Name() string   { return b.PName }
func (b *Base) Server() string { return b.PServer }
func (b *Base) Port() int      { return b.PPort }

func splitComma(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

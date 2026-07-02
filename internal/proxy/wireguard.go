package proxy

type WireGuard struct {
	Base
	PrivateKey    string   `survey:"private_key"`
	PublicKey     string   `survey:"public_key"`
	PresharedKey  string   `survey:"preshared_key"`
	LocalAddress  string   `survey:"local_address"`
	DNS           string   `survey:"dns"`
	MTU           int      `survey:"mtu"`
	AllowedIPs    string   `survey:"allowed_ips"`
	ReservedBits  string   `survey:"reserved_bits"`
	UDP           bool     `survey:"udp"`
}

func NewWireGuard() *WireGuard {
	return &WireGuard{
		MTU: 1420,
		UDP: true,
	}
}

func (w *WireGuard) Protocol() Protocol { return ProtoWireGuard }

func (w *WireGuard) ToMap() map[string]any {
	m := map[string]any{
		"name":         w.Name(),
		"type":         string(ProtoWireGuard),
		"server":       w.Server(),
		"port":         w.Port(),
		"private-key":  w.PrivateKey,
		"public-key":   w.PublicKey,
		"udp":          w.UDP,
	}
	if w.PresharedKey != "" {
		m["preshared-key"] = w.PresharedKey
	}
	if w.LocalAddress != "" {
		m["local-address"] = w.LocalAddress
	}
	if w.DNS != "" {
		m["dns"] = w.DNS
	}
	if w.MTU > 0 {
		m["mtu"] = w.MTU
	}
	if w.AllowedIPs != "" {
		m["allowed-ips"] = splitComma(w.AllowedIPs)
	}
	if w.ReservedBits != "" {
		m["reserved-bits"] = w.ReservedBits
	}
	return m
}

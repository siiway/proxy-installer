package proxy

type Trojan struct {
	Base
	Password           string   `survey:"password"`
	Sni                string   `survey:"sni"`
	SkipCert           bool     `survey:"skip_cert"`
	Network            string   `survey:"network"`
	ClientFingerprint  string   `survey:"client_fingerprint"`
	ALPN               string   `survey:"alpn"`
	UDP                bool     `survey:"udp"`
}

func NewTrojan() *Trojan {
	return &Trojan{
		Network: "tcp",
		UDP:     true,
	}
}

func (t *Trojan) Protocol() Protocol { return ProtoTrojan }

func (t *Trojan) ToMap() map[string]any {
	m := map[string]any{
		"name":     t.Name(),
		"type":     string(ProtoTrojan),
		"server":   t.Server(),
		"port":     t.Port(),
		"password": t.Password,
		"udp":      t.UDP,
	}
	if t.Sni != "" {
		m["sni"] = t.Sni
	}
	if t.SkipCert {
		m["skip-cert-verify"] = true
	}
	if t.ClientFingerprint != "" {
		m["client-fingerprint"] = t.ClientFingerprint
	}
	if t.ALPN != "" {
		m["alpn"] = splitComma(t.ALPN)
	}
	if t.Network != "" && t.Network != "tcp" {
		m["network"] = t.Network
	}
	return m
}

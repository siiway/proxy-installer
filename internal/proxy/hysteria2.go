package proxy

type Hysteria2 struct {
	Base
	Password           string   `survey:"password"`
	Sni                string   `survey:"sni"`
	SkipCert           bool     `survey:"skip_cert"`
	UpMbps             int      `survey:"up_mbps"`
	DownMbps           int      `survey:"down_mbps"`
	PortParam          string   `survey:"port_param"`
	Obfs               string   `survey:"obfs"`
	ObfsPassword       string   `survey:"obfs_password"`
	ALPN               string   `survey:"alpn"`
	ClientFingerprint  string   `survey:"client_fingerprint"`
}

func NewHysteria2() *Hysteria2 {
	return &Hysteria2{}
}

func (h *Hysteria2) Protocol() Protocol { return ProtoHysteria2 }

func (h *Hysteria2) ToMap() map[string]any {
	m := map[string]any{
		"name":     h.Name(),
		"type":     string(ProtoHysteria2),
		"server":   h.Server(),
		"port":     h.Port(),
		"password": h.Password,
	}
	if h.UpMbps > 0 {
		m["up"] = h.UpMbps
	}
	if h.DownMbps > 0 {
		m["down"] = h.DownMbps
	}
	if h.Sni != "" {
		m["sni"] = h.Sni
	}
	if h.SkipCert {
		m["skip-cert-verify"] = true
	}
	if h.PortParam != "" {
		m["port-param"] = h.PortParam
	}
	if h.Obfs != "" {
		m["obfs"] = h.Obfs
		if h.ObfsPassword != "" {
			m["obfs-password"] = h.ObfsPassword
		}
	}
	if h.ALPN != "" {
		m["alpn"] = splitComma(h.ALPN)
	}
	if h.ClientFingerprint != "" {
		m["client-fingerprint"] = h.ClientFingerprint
	}
	return m
}

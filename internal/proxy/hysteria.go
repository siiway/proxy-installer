package proxy

type Hysteria struct {
	Base
	AuthStr    string `survey:"auth_str"`
	UpMbps     int    `survey:"up_mbps"`
	DownMbps   int    `survey:"down_mbps"`
	HProtocol  string `survey:"hprotocol"`
	Sni        string `survey:"sni"`
	SkipCert   bool   `survey:"skip_cert"`
	Obfs       string `survey:"obfs"`
	PortParam  string `survey:"port_param"`
}

func NewHysteria() *Hysteria {
	return &Hysteria{
		HProtocol: "udp",
	}
}

func (h *Hysteria) Protocol() Protocol { return ProtoHysteria }

func (h *Hysteria) ToMap() map[string]any {
	m := map[string]any{
		"name":     h.Name(),
		"type":     string(ProtoHysteria),
		"server":   h.Server(),
		"port":     h.Port(),
		"protocol": h.HProtocol,
	}
	if h.UpMbps > 0 {
		m["up"] = h.UpMbps
	}
	if h.DownMbps > 0 {
		m["down"] = h.DownMbps
	}
	if h.AuthStr != "" {
		m["auth-str"] = h.AuthStr
	}
	if h.Sni != "" {
		m["sni"] = h.Sni
	}
	if h.SkipCert {
		m["skip-cert-verify"] = true
	}
	if h.Obfs != "" {
		m["obfs"] = h.Obfs
	}
	if h.PortParam != "" {
		m["port-param"] = h.PortParam
	}
	return m
}

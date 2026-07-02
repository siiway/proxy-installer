package proxy

type HTTP struct {
	Base
	Username string `survey:"username"`
	Password string `survey:"password"`
	TLS      bool   `survey:"tls"`
	Sni      string `survey:"sni"`
	SkipCert bool   `survey:"skip_cert"`
}

func NewHTTP() *HTTP {
	return &HTTP{}
}

func (h *HTTP) Protocol() Protocol { return ProtoHTTP }

func (h *HTTP) ToMap() map[string]any {
	m := map[string]any{
		"name":   h.Name(),
		"type":   string(ProtoHTTP),
		"server": h.Server(),
		"port":   h.Port(),
	}
	if h.Username != "" {
		m["username"] = h.Username
	}
	if h.Password != "" {
		m["password"] = h.Password
	}
	if h.TLS {
		m["tls"] = true
		if h.Sni != "" {
			m["sni"] = h.Sni
		}
		if h.SkipCert {
			m["skip-cert-verify"] = true
		}
	}
	return m
}

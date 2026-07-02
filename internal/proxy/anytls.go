package proxy

type AnyTLS struct {
	Base
	Password        string   `survey:"password"`
	Sni             string   `survey:"sni"`
	SkipCert        bool     `survey:"skip_cert"`
	ClientFingerprint string `survey:"client_fingerprint"`
	UDP             bool     `survey:"udp"`
	ALPN            string   `survey:"alpn"`
	IdleCheck       int      `survey:"idle_check"`
	IdleTimeout     int      `survey:"idle_timeout"`
	MinIdle         int      `survey:"min_idle"`
}

func NewAnyTLS() *AnyTLS {
	return &AnyTLS{
		ClientFingerprint: "chrome",
		UDP:               true,
		IdleCheck:         30,
		IdleTimeout:       30,
	}
}

func (a *AnyTLS) Protocol() Protocol { return ProtoAnyTLS }

func (a *AnyTLS) ToMap() map[string]any {
	m := map[string]any{
		"name":               a.Name(),
		"type":               string(ProtoAnyTLS),
		"server":             a.Server(),
		"port":               a.Port(),
		"password":           a.Password,
		"udp":                a.UDP,
		"client-fingerprint": a.ClientFingerprint,
	}
	if a.Sni != "" {
		m["sni"] = a.Sni
	}
	if a.SkipCert {
		m["skip-cert-verify"] = true
	}
	if a.IdleCheck > 0 {
		m["idle-session-check-interval"] = a.IdleCheck
	}
	if a.IdleTimeout > 0 {
		m["idle-session-timeout"] = a.IdleTimeout
	}
	if a.MinIdle > 0 {
		m["min-idle-session"] = a.MinIdle
	}
	if a.ALPN != "" {
		m["alpn"] = splitComma(a.ALPN)
	}
	return m
}

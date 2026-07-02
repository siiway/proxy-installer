package proxy

type TUIC struct {
	Base
	UUID              string   `survey:"uuid"`
	Password          string   `survey:"password"`
	Sni               string   `survey:"sni"`
	SkipCert          bool     `survey:"skip_cert"`
	Heartbeat         int      `survey:"heartbeat"`
	Congestion        string   `survey:"congestion"`
	UDPRelay          bool     `survey:"udp_relay"`
	ALPN              string   `survey:"alpn"`
	ClientFingerprint string   `survey:"client_fingerprint"`
	MaxUX             int      `survey:"max_ux"`
}

func NewTUIC() *TUIC {
	return &TUIC{
		Heartbeat:  3,
		Congestion: "bbr",
		UDPRelay:   true,
	}
}

func (t *TUIC) Protocol() Protocol { return ProtoTUIC }

func (t *TUIC) ToMap() map[string]any {
	m := map[string]any{
		"name":       t.Name(),
		"type":       string(ProtoTUIC),
		"server":     t.Server(),
		"port":       t.Port(),
		"uuid":       t.UUID,
		"password":   t.Password,
		"heartbeat":  t.Heartbeat,
		"congestion": t.Congestion,
		"udp-relay":  t.UDPRelay,
	}
	if t.Sni != "" {
		m["sni"] = t.Sni
	}
	if t.SkipCert {
		m["skip-cert-verify"] = true
	}
	if t.ALPN != "" {
		m["alpn"] = splitComma(t.ALPN)
	}
	if t.ClientFingerprint != "" {
		m["client-fingerprint"] = t.ClientFingerprint
	}
	if t.MaxUX > 0 {
		m["max-ux"] = t.MaxUX
	}
	return m
}

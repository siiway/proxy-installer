package proxy

type VLESS struct {
	Base
	UUID              string   `survey:"uuid"`
	TLS               bool     `survey:"tls"`
	Sni               string   `survey:"sni"`
	SkipCert          bool     `survey:"skip_cert"`
	Network           string   `survey:"network"`
	Flow              string   `survey:"flow"`
	ClientFingerprint string   `survey:"client_fingerprint"`
	ALPN              string   `survey:"alpn"`
	UDP               bool     `survey:"udp"`
	PacketEncoding    string   `survey:"packet_encoding"`
}

func NewVLESS() *VLESS {
	return &VLESS{
		Network:         "tcp",
		PacketEncoding:  "packet",
		UDP:             true,
	}
}

func (v *VLESS) Protocol() Protocol { return ProtoVLESS }

func (v *VLESS) ToMap() map[string]any {
	m := map[string]any{
		"name":            v.Name(),
		"type":            string(ProtoVLESS),
		"server":          v.Server(),
		"port":            v.Port(),
		"uuid":            v.UUID,
		"tls":             v.TLS,
		"network":         v.Network,
		"udp":             v.UDP,
		"packet-encoding": v.PacketEncoding,
	}
	if v.Flow != "" {
		m["flow"] = v.Flow
	}
	if v.TLS {
		if v.Sni != "" {
			m["sni"] = v.Sni
		}
		if v.SkipCert {
			m["skip-cert-verify"] = true
		}
		if v.ClientFingerprint != "" {
			m["client-fingerprint"] = v.ClientFingerprint
		}
		if v.ALPN != "" {
			m["alpn"] = splitComma(v.ALPN)
		}
	}
	return m
}

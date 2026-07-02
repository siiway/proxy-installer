package proxy

type VMess struct {
	Base
	UUID              string   `survey:"uuid"`
	AlterID           int      `survey:"alter_id"`
	Cipher            string   `survey:"cipher"`
	TLS               bool     `survey:"tls"`
	Sni               string   `survey:"sni"`
	SkipCert          bool     `survey:"skip_cert"`
	Network           string   `survey:"network"`
	ClientFingerprint string   `survey:"client_fingerprint"`
	ALPN              string   `survey:"alpn"`
	UDP               bool     `survey:"udp"`
	PacketEncoding    string   `survey:"packet_encoding"`
}

func NewVMess() *VMess {
	return &VMess{
		Cipher:         "auto",
		Network:        "tcp",
		PacketEncoding: "packet",
		UDP:            true,
	}
}

func (v *VMess) Protocol() Protocol { return ProtoVMess }

func (v *VMess) ToMap() map[string]any {
	m := map[string]any{
		"name":            v.Name(),
		"type":            string(ProtoVMess),
		"server":          v.Server(),
		"port":            v.Port(),
		"uuid":            v.UUID,
		"alterId":         v.AlterID,
		"cipher":          v.Cipher,
		"tls":             v.TLS,
		"network":         v.Network,
		"udp":             v.UDP,
		"packet-encoding": v.PacketEncoding,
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

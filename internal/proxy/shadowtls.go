package proxy

type ShadowTLS struct {
	Base
	Password      string `survey:"password"`
	Sni           string `survey:"sni"`
	SkipCert      bool   `survey:"skip_cert"`
	Version       int    `survey:"version"`
	PortParam     string `survey:"port_param"`
	Fill         string `survey:"fill"`
}

func NewShadowTLS() *ShadowTLS {
	return &ShadowTLS{
		Version: 3,
	}
}

func (s *ShadowTLS) Protocol() Protocol { return ProtoShadowTLS }

func (s *ShadowTLS) ToMap() map[string]any {
	m := map[string]any{
		"name":    s.Name(),
		"type":    string(ProtoShadowTLS),
		"server":  s.Server(),
		"port":    s.Port(),
		"version": s.Version,
	}
	if s.Password != "" {
		m["password"] = s.Password
	}
	if s.Sni != "" {
		m["sni"] = s.Sni
	}
	if s.SkipCert {
		m["skip-cert-verify"] = true
	}
	if s.PortParam != "" {
		m["port-param"] = s.PortParam
	}
	if s.Fill != "" {
		m["fill"] = s.Fill
	}
	return m
}

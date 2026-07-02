package proxy

type SOCKS5 struct {
	Base
	Username string `survey:"username"`
	Password string `survey:"password"`
	UDP      bool   `survey:"udp"`
	SkipCert bool   `survey:"skip_cert"`
}

func NewSOCKS5() *SOCKS5 {
	return &SOCKS5{UDP: true}
}

func (s *SOCKS5) Protocol() Protocol { return ProtoSOCKS5 }

func (s *SOCKS5) ToMap() map[string]any {
	m := map[string]any{
		"name":   s.Name(),
		"type":   string(ProtoSOCKS5),
		"server": s.Server(),
		"port":   s.Port(),
		"udp":    s.UDP,
	}
	if s.Username != "" {
		m["username"] = s.Username
	}
	if s.Password != "" {
		m["password"] = s.Password
	}
	if s.SkipCert {
		m["skip-cert-verify"] = true
	}
	return m
}

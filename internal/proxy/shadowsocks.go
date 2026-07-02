package proxy

type Shadowsocks struct {
	Base
	Password   string `survey:"password"`
	Cipher     string `survey:"cipher"`
	Plugin     string `survey:"plugin"`
	PluginOpts string `survey:"plugin_opts"`
	UDP        bool   `survey:"udp"`
}

func NewShadowsocks() *Shadowsocks {
	return &Shadowsocks{
		Cipher: "aes-256-gcm",
		UDP:    true,
	}
}

func (s *Shadowsocks) Protocol() Protocol { return ProtoShadowsocks }

func (s *Shadowsocks) ToMap() map[string]any {
	m := map[string]any{
		"name":     s.Name(),
		"type":     string(ProtoShadowsocks),
		"server":   s.Server(),
		"port":     s.Port(),
		"password": s.Password,
		"cipher":   s.Cipher,
		"udp":      s.UDP,
	}
	if s.Plugin != "" {
		m["plugin"] = s.Plugin
		if s.PluginOpts != "" {
			m["plugin-opts"] = s.PluginOpts
		}
	}
	return m
}

package service

import (
	"fmt"
	"os"

	"github.com/siiway/proxy-installer/internal/config"
)

func systemdUnit() string {
	return fmt.Sprintf(`[Unit]
Description=Mihomo Proxy Service
After=network.target network-online.target
Wants=network-online.target

[Service]
Type=simple
User=mihomo
Group=mihomo
ExecStart=%s -d %s
ExecReload=/bin/kill -HUP $MAINPID
Restart=on-failure
RestartSec=5
LimitNOFILE=65535
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
CapabilityBoundingSet=CAP_NET_ADMIN CAP_NET_BIND_SERVICE CAP_NET_RAW
AmbientCapabilities=CAP_NET_ADMIN CAP_NET_BIND_SERVICE CAP_NET_RAW

[Install]
WantedBy=multi-user.target
`, config.MihomoBinaryPath(), config.MihomoWorkDir())
}

type Systemd struct{}

func (s *Systemd) Name() string { return "systemd" }

func (s *Systemd) Install() error {
	unit := systemdUnit()
	if err := os.WriteFile(config.ServiceUnitPath(), []byte(unit), 0o644); err != nil {
		return err
	}
	if err := command("systemctl", "daemon-reload").Run(); err != nil {
		return err
	}
	if err := command("systemctl", "enable", "mihomo").Run(); err != nil {
		return err
	}
	return command("systemctl", "start", "mihomo").Run()
}

func (s *Systemd) Uninstall() error {
	_ = command("systemctl", "stop", "mihomo").Run()
	_ = command("systemctl", "disable", "mihomo").Run()
	_ = os.Remove(config.ServiceUnitPath())
	_ = command("systemctl", "daemon-reload").Run()
	return nil
}

func (s *Systemd) Start() error {
	return command("systemctl", "start", "mihomo").Run()
}

func (s *Systemd) Stop() error {
	return command("systemctl", "stop", "mihomo").Run()
}

func (s *Systemd) Restart() error {
	return command("systemctl", "restart", "mihomo").Run()
}

func (s *Systemd) Status() (bool, error) {
	err := command("systemctl", "is-active", "--quiet", "mihomo").Run()
	return err == nil, err
}

func (s *Systemd) Logs(lines int) (string, error) {
	out, err := command("journalctl", "-u", "mihomo", "-n", fmt.Sprintf("%d", lines), "--no-pager").Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

package service

import (
	"fmt"
	"os"

	"github.com/siiway/proxy-installer/internal/config"
)

func openRCInit() string {
	return fmt.Sprintf(`#!/sbin/openrc-run

description="Mihomo Proxy Service"

command="%s"
command_args="-d %s"
command_background=true
pidfile="/run/mihomo.pid"
output_log="/var/log/mihomo.log"
error_log="/var/log/mihomo.log"

depend() {
	need net
	after firewall
}
`, config.MihomoBinaryPath(), config.MihomoWorkDir())
}

type OpenRC struct{}

func (o *OpenRC) Name() string { return "openrc" }

func (o *OpenRC) Install() error {
	initScript := openRCInit()
	if err := os.WriteFile(config.ServiceOpenRCPath(), []byte(initScript), 0o755); err != nil {
		return err
	}
	if err := command("rc-update", "add", "mihomo", "default").Run(); err != nil {
		return err
	}
	return command("rc-service", "mihomo", "start").Run()
}

func (o *OpenRC) Uninstall() error {
	_ = command("rc-service", "mihomo", "stop").Run()
	_ = command("rc-update", "delete", "mihomo", "default").Run()
	_ = os.Remove(config.ServiceOpenRCPath())
	return nil
}

func (o *OpenRC) Start() error {
	return command("rc-service", "mihomo", "start").Run()
}

func (o *OpenRC) Stop() error {
	return command("rc-service", "mihomo", "stop").Run()
}

func (o *OpenRC) Restart() error {
	return command("rc-service", "mihomo", "restart").Run()
}

func (o *OpenRC) Status() (bool, error) {
	err := command("rc-service", "mihomo", "status").Run()
	return err == nil, err
}

func (o *OpenRC) Logs(lines int) (string, error) {
	out, err := command("tail", "-n", fmt.Sprintf("%d", lines), config.LogFilePath()).Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

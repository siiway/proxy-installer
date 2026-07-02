package service

import "os/exec"

type Manager interface {
	Name() string
	Install() error
	Uninstall() error
	Start() error
	Stop() error
	Restart() error
	Status() (bool, error)
	Logs(lines int) (string, error)
}

func Detect() Manager {
	if hasSystemd() {
		return &Systemd{}
	}
	if hasOpenRC() {
		return &OpenRC{}
	}
	return nil
}

func Active(name string) bool {
	if hasSystemd() {
		return exec.Command("systemctl", "is-active", "--quiet", name).Run() == nil
	}
	if hasOpenRC() {
		return exec.Command("rc-service", name, "status").Run() == nil
	}
	return false
}

func hasSystemd() bool {
	return exec.Command("systemctl", "--version").Run() == nil
}

func hasOpenRC() bool {
	return exec.Command("rc-service", "--version").Run() == nil
}

func command(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	return cmd
}

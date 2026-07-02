package cli

import (
	"fmt"

	"github.com/siiway/proxy-installer/internal/install"
	"github.com/AlecAivazis/survey/v2"
)

func installMihomoFlow() error {
	confirm := false
	prompt := &survey.Confirm{
		Message: "确定要安装 mihomo 吗?",
		Default: true,
	}
	if err := survey.AskOne(prompt, &confirm); err != nil {
		return err
	}
	if !confirm {
		return nil
	}

	if err := install.InstallMihomo(); err != nil {
		return err
	}
	return nil
}

func uninstallMihomoFlow() error {
	confirm := false
	prompt := &survey.Confirm{
		Message: "确定要卸载 mihomo 吗?",
		Default: false,
	}
	if err := survey.AskOne(prompt, &confirm); err != nil {
		return err
	}
	if !confirm {
		return nil
	}

	return install.Uninstall()
}

func showLogsFlow() {
	lines := "50"
	prompt := &survey.Input{
		Message: "显示行数",
		Default: "50",
	}
	_ = survey.AskOne(prompt, &lines)

	n := 50
	_, _ = fmt.Sscanf(lines, "%d", &n)
	if n <= 0 {
		n = 50
	}

	if err := install.ShowLogs(n); err != nil {
		fmt.Printf("查看日志失败: %v\n", err)
	}
}

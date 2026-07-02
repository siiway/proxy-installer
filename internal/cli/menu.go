package cli

import (
	"fmt"
	"strings"

	"github.com/siiway/proxy-installer/internal/install"
)

func printErr(err error) {
	if err != nil && !strings.Contains(err.Error(), "interrupt") {
		fmt.Printf("%s错误: %v%s\n", red, err, reset)
	}
}

func Run() error {
	for {
		title := "Mihomo 代理管理器"
		fmt.Printf("  %s%s%s %s\n", bold, cyan, title, reset)
		fmt.Println("  状态: " + statusLine())

		opts := []string{}
		info := install.Check()
		if info.Status == install.StatusNotInstalled {
			opts = append(opts, "安装 mihomo")
		} else {
			opts = append(opts,
				"卸载 mihomo",
				"更新 mihomo",
			)
			if info.Status == install.StatusRunning {
				opts = append(opts, "重启服务")
			}
			opts = append(opts,
				"查看状态",
				"查看日志",
				"配置代理",
				"生成配置",
				"快速模板",
				"查看连接信息",
			)
		}
		opts = append(opts, "退出")

		sel, err := menuSelect("请选择操作:", opts)
		if err != nil {
			return err
		}

		switch sel {
		case "安装 mihomo":
			printErr(installMihomoFlow())
		case "卸载 mihomo":
			printErr(uninstallMihomoFlow())
		case "更新 mihomo":
			if err := install.Update(); err != nil {
				printErr(fmt.Errorf("更新失败: %w", err))
			}
		case "重启服务":
			if err := install.RestartService(); err != nil {
				printErr(fmt.Errorf("重启失败: %w", err))
			} else {
				fmt.Printf("%s✔%s 服务已重启\n", green, reset)
			}
		case "查看状态":
			showStatus()
		case "查看日志":
			showLogsFlow()
		case "配置代理":
			printErr(configProxyFlow())
		case "生成配置":
			printErr(generateConfigFlow())
		case "快速模板":
			printErr(templateFlow())
		case "查看连接信息":
			printErr(showShareFlow())
		case "退出":
			fmt.Println("再见!")
			return nil
		}
	}
}

func statusLine() string {
	info := install.Check()
	switch info.Status {
	case install.StatusNotInstalled:
		return red + "未安装" + reset
	case install.StatusInstalled:
		return yellow + "已安装 (未运行)" + reset
	case install.StatusRunning:
		return green + "运行中" + reset
	default:
		return ""
	}
}

func showStatus() {
	info := install.Check()
	fmt.Printf("mihomo 状态: %s\n", statusLine())
	if info.Version != "" {
		fmt.Printf("版本: %s\n", cyan+info.Version+reset)
	}
}



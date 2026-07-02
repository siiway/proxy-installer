package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/siiway/proxy-installer/internal/cli"
)

func main() {
	if os.Getenv("PROXY_INSTALLER_ROOT") == "" && os.Geteuid() != 0 {
		fmt.Println("此程序需要 root 权限运行，请使用 sudo")
		fmt.Println("提示: 设置 PROXY_INSTALLER_ROOT 可切换到测试模式，无需 root")
		os.Exit(1)
	}

	if err := cli.Run(); err != nil {
		if strings.Contains(err.Error(), "interrupt") {
			fmt.Println("\n已退出")
			os.Exit(0)
		}
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}
}

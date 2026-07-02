package cli

import (
	"fmt"
	"strings"

	"github.com/siiway/proxy-installer/pkg/links"
)

func showShareFlow() error {
	proxies, err := loadProxies()
	if err != nil {
		return err
	}
	if len(proxies) == 0 {
		fmt.Println(dim + "暂无代理配置，请先添加代理" + reset)
		return nil
	}

	section("查看连接信息")
	_, p, ok := selectProxy("选择代理:", proxies)
	if !ok {
		return nil
	}

	info := links.Generate(p)

	fmt.Println()
	fmt.Printf("  %s名称:%s %s\n", bold, reset, info.Name)
	fmt.Printf("  %s协议:%s %s\n", bold, reset, protocolColor(info.Protocol))
	fmt.Println()

	format, err := chooseFormat()
	if err != nil {
		return err
	}
	if format == "取消" {
		return nil
	}

	switch format {
	case "分享链接 (vmess/vless/trojan/ss...)":
		fmt.Println()
		fmt.Printf("  %s%s%s\n", cyan, info.Share, reset)
	case "Clash/mihomo 配置片段":
		fmt.Println()
		for _, line := range strings.Split(info.Clash, "\n") {
			if line != "" {
				fmt.Printf("  %s\n", line)
			}
		}
	case "全部显示":
		fmt.Println()
		fmt.Printf("  %s━━━ 分享链接 ━━━%s\n", cyan, reset)
		fmt.Printf("  %s%s%s\n", cyan, info.Share, reset)
		fmt.Println()
		fmt.Printf("  %s━━━ Clash/mihomo 配置片段 ━━━%s\n", cyan, reset)
		for _, line := range strings.Split(info.Clash, "\n") {
			if line != "" {
				fmt.Printf("  %s\n", line)
			}
		}
	}

	fmt.Println()
	return nil
}

func chooseFormat() (string, error) {
	return menuSelect("选择输出格式:", []string{
		"分享链接 (vmess/vless/trojan/ss...)",
		"Clash/mihomo 配置片段",
		"全部显示",
		"取消",
	})
}

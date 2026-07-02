package cli

import (
	"fmt"

	"github.com/AlecAivazis/survey/v2"
)

func menuSelect(msg string, opts []string) (string, error) {
	return menuSelectWithDesc(msg, opts, nil)
}

func menuSelectWithDesc(msg string, opts []string, desc func(value string, idx int) string) (string, error) {
	fmt.Println()
	for i, opt := range opts {
		label := fmt.Sprintf("  %s%2d%s %s", bold, i+1, reset, opt)
		if desc != nil {
			if d := desc(opt, i); d != "" {
				label += " " + dim + d + reset
			}
		}
		fmt.Println(label)
	}

	var n int
	prompt := &survey.Input{
		Message: msg,
		Help:    fmt.Sprintf("输入 1-%d 后按 Enter, 输入 0 取消", len(opts)),
	}
	if err := survey.AskOne(prompt, &n, survey.WithValidator(func(val any) error {
		v, ok := val.(int)
		if !ok || v < 0 || v > len(opts) {
			return fmt.Errorf("请输入 1-%d 之间的数字, 0 取消", len(opts))
		}
		return nil
	})); err != nil {
		return "", err
	}
	if n == 0 {
		return "", fmt.Errorf("interrupt")
	}
	return opts[n-1], nil
}

const (
	reset = "\033[0m"
	bold  = "\033[1m"
	dim   = "\033[2m"

	black   = "\033[30m"
	red     = "\033[31m"
	green   = "\033[32m"
	yellow  = "\033[33m"
	blue    = "\033[34m"
	magenta = "\033[35m"
	cyan    = "\033[36m"
	white   = "\033[37m"
)

func section(title string) {
	fmt.Println()
	fmt.Printf("  %s%s%s %s\n", bold, cyan, title, reset)
	fmt.Println(string(cyan) + "  " + "─"+reset)
}

func protocolColor(p string) string {
	colors := map[string]string{
		"vmess":       red,
		"vless":       yellow,
		"trojan":      blue,
		"shadowsocks": green,
		"socks5":      cyan,
		"http":        magenta,
		"hysteria":    cyan,
		"hysteria2":   cyan,
		"anytls":      magenta,
		"shadowtls":   blue,
		"tuic":        yellow,
		"wireguard":   green,
	}
	c, ok := colors[p]
	if !ok {
		return p
	}
	return c + p + reset
}

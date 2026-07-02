package cli

import (
	"fmt"

	"github.com/siiway/proxy-installer/internal/config"
	"github.com/siiway/proxy-installer/internal/install"
	"github.com/AlecAivazis/survey/v2"
)

func templateFlow() error {
	sel, err := menuSelect("配置生成方式", []string{
		"选择内置模板",
		"从链接导入",
		"从本地文件导入",
		"取消",
	})
	if err != nil {
		return err
	}

	switch sel {
	case "选择内置模板":
		return selectBuiltinTemplate()
	case "从链接导入":
		return importFromURL()
	case "从本地文件导入":
		return importFromFile()
	default:
		return nil
	}
}

func selectBuiltinTemplate() error {
	templates := config.Templates()
	opts := make([]string, 0, len(templates)+1)
	for _, t := range templates {
		opts = append(opts, t.Name)
	}
	opts = append(opts, "取消")

	desc := func(value string, idx int) string {
		for _, t := range templates {
			if t.Name == value {
				return t.Description
			}
		}
		return ""
	}

	sel, err := menuSelectWithDesc("选择配置模板", opts, desc)
	if err != nil {
		return nil
	}
	if sel == "取消" {
		return nil
	}

	var selected *config.Template
	for _, t := range templates {
		if t.Name == sel {
			selected = t
			break
		}
	}
	if selected == nil {
		return nil
	}

	if err := confirmAndApply("内置模板", selected.Name, selected.Description); err != nil {
		return err
	}

	data, err := config.MarshalConfig(selected.Config)
	if err != nil {
		return err
	}

	return writeAndRestart(data)
}

func importFromURL() error {
	urlPrompt := &survey.Input{
		Message: "配置链接 (GitHub Raw / 直链)",
		Help:    "支持 raw.githubusercontent.com、gist 等直链",
	}

	var url string
	if err := survey.AskOne(urlPrompt, &url, survey.WithValidator(survey.Required)); err != nil {
		return err
	}

	fmt.Println("正在下载配置...")
	data, err := config.FetchFromURL(url)
	if err != nil {
		return fmt.Errorf("下载失败: %w", err)
	}

	fmt.Println("正在解析配置...")
	cfg, err := config.ImportConfig(data)
	if err != nil {
		return err
	}

	fmt.Printf("已识别: %d 个代理节点, 模式: %s\n", len(cfg.Proxies), cfg.Mode)

	if err := confirmAndApply("链接", url, ""); err != nil {
		return err
	}

	return writeAndRestart(data)
}

func importFromFile() error {
	filePrompt := &survey.Input{
		Message: "本地配置文件路径",
		Help:    "如 /home/user/mihomo.yaml",
	}

	var path string
	if err := survey.AskOne(filePrompt, &path, survey.WithValidator(survey.Required)); err != nil {
		return err
	}

	data, err := config.ReadLocalFile(path)
	if err != nil {
		return fmt.Errorf("读取文件失败: %w", err)
	}

	fmt.Println("正在解析配置...")
	cfg, err := config.ImportConfig(data)
	if err != nil {
		return err
	}

	fmt.Printf("已识别: %d 个代理节点, 模式: %s\n", len(cfg.Proxies), cfg.Mode)

	if err := confirmAndApply("本地文件", path, ""); err != nil {
		return err
	}

	return writeAndRestart(data)
}

func confirmAndApply(sourceType, sourceName, desc string) error {
	if config.ConfigExists() {
		fmt.Println("检测到已有配置，正在备份...")
		if err := config.BackupConfig(); err != nil {
			fmt.Printf("备份失败: %v\n", err)
		}
	}

	msg := fmt.Sprintf("确定使用「%s」的配置吗?", sourceName)
	if desc != "" {
		msg = fmt.Sprintf("确定使用「%s」模板生成配置吗?\n  %s", sourceName, desc)
	}

	confirm := false
	prompt := &survey.Confirm{
		Message: msg,
		Default: true,
	}
	if err := survey.AskOne(prompt, &confirm); err != nil {
		return err
	}
	if !confirm {
		return fmt.Errorf("已取消")
	}
	return nil
}

func writeAndRestart(data []byte) error {
	if err := config.WriteConfig(data); err != nil {
		return err
	}

	fmt.Printf("配置文件已生成: %s\n", config.ConfigFile)

	apply := false
	prompt := &survey.Confirm{
		Message: "是否立即重启 mihomo 应用新配置?",
		Default: true,
	}
	if err := survey.AskOne(prompt, &apply); err != nil {
		return err
	}
	if apply {
		if err := install.RestartService(); err != nil {
			fmt.Printf("重启失败: %v\n", err)
		} else {
			fmt.Println("mihomo 已重启")
		}
	}

	edit := false
	prompt2 := &survey.Confirm{
		Message: "是否立即添加代理节点?",
		Default: true,
	}
	if err := survey.AskOne(prompt2, &edit); err != nil {
		return err
	}
	if edit {
		return addProxyFlow()
	}

	return nil
}

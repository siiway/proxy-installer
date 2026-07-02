package install

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/siiway/proxy-installer/internal/config"
	"github.com/siiway/proxy-installer/internal/service"
)

const (
	repoOwner = "MetaCubeX"
	repoName  = "mihomo"
	apiURL    = "https://api.github.com/repos/" + repoOwner + "/" + repoName + "/releases/latest"
)

type Status int

const (
	StatusNotInstalled Status = iota
	StatusInstalled
	StatusRunning
)

type Info struct {
	Version string
	Status  Status
}

func Check() *Info {
	info := &Info{Status: StatusNotInstalled}
	if _, err := os.Stat(config.MihomoBinaryPath()); err == nil {
		info.Status = StatusInstalled
	}
	if service.Active("mihomo") {
		info.Status = StatusRunning
	}
	return info
}

type Release struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name        string `json:"name"`
		DownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

func fetchLatestRelease() (*Release, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("获取版本信息失败: HTTP %d", resp.StatusCode)
	}

	var release Release
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, err
	}
	return &release, nil
}

func assetName() string {
	arch := runtime.GOARCH
	switch arch {
	case "amd64":
		arch = "amd64"
	case "arm64":
		arch = "arm64"
	}
	goos := runtime.GOOS
	return fmt.Sprintf("%s-%s-%s", repoName, goos, arch)
}

func findAsset(release *Release, suffix string) string {
	for _, a := range release.Assets {
		if strings.Contains(a.Name, suffix) {
			return a.DownloadURL
		}
	}
	return ""
}

func DownloadLatest(progress func(current, total int64)) (string, error) {
	release, err := fetchLatestRelease()
	if err != nil {
		return "", err
	}

	name := assetName()
	var url, archiveName string
	for _, s := range []string{name + ".tar.gz", name + ".zip"} {
		u := findAsset(release, s)
		if u != "" {
			url = u
			archiveName = s
			break
		}
	}
	if url == "" {
		return "", fmt.Errorf("未找到匹配的下载文件: %s", name)
	}

	tmpFile, err := os.CreateTemp("", "mihomo-*"+archiveName)
	if err != nil {
		return "", err
	}
	defer func() { _ = tmpFile.Close() }()

	if err := downloadFile(url, tmpFile, progress); err != nil {
		_ = os.Remove(tmpFile.Name())
		return "", err
	}

	checksumURL := findAsset(release, archiveName+".sha256sum")
	if checksumURL != "" {
		if err := verifyChecksum(checksumURL, tmpFile.Name()); err != nil {
			_ = os.Remove(tmpFile.Name())
			return "", fmt.Errorf("校验和验证失败: %w", err)
		}
	}

	return tmpFile.Name(), nil
}

func downloadFile(url string, dst *os.File, progress func(current, total int64)) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	total := resp.ContentLength
	var written int64
	buf := make([]byte, 32*1024)
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := dst.Write(buf[:n]); werr != nil {
				return werr
			}
			written += int64(n)
			if progress != nil {
				progress(written, total)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func verifyChecksum(checksumURL, filePath string) error {
	resp, err := http.Get(checksumURL)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	parts := strings.Fields(string(data))
	if len(parts) < 2 {
		return fmt.Errorf("无法解析校验和文件")
	}

	expected := parts[0]
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	got := fmt.Sprintf("%x", h.Sum(nil))

	if !strings.EqualFold(got, expected) {
		return fmt.Errorf("校验和不匹配: 期待 %s, 实际 %s", expected, got)
	}
	return nil
}

func ExtractArchive(archivePath string) error {
	if strings.HasSuffix(archivePath, ".zip") {
		return extractZip(archivePath)
	}
	return extractTarGz(archivePath)
}

func extractTarGz(archivePath string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	gr, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer func() { _ = gr.Close() }()

	tr := tar.NewReader(gr)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if header.Typeflag != tar.TypeReg {
			continue
		}
		if !isMihomoBinary(header.Name) {
			continue
		}
		return writeBinary(tr)
	}
	return fmt.Errorf("未在压缩包中找到 mihomo 可执行文件")
}

func extractZip(archivePath string) error {
	r, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()

	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if !isMihomoBinary(f.Name) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		err = writeBinary(rc)
		_ = rc.Close()
		return err
	}
	return fmt.Errorf("未在压缩包中找到 mihomo 可执行文件")
}

func isMihomoBinary(name string) bool {
	base := filepath.Base(name)
	return strings.Contains(base, "mihomo") || strings.Contains(base, "clash")
}

func writeBinary(r io.Reader) error {
	binaryDir := filepath.Dir(config.MihomoBinaryPath())
	if err := os.MkdirAll(binaryDir, 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(config.MihomoBinaryPath(), os.O_CREATE|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, r); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func InstallMihomo() error {
	info := Check()
	if info.Status != StatusNotInstalled {
		return fmt.Errorf("mihomo 已安装")
	}

	fmt.Println("正在下载最新版 mihomo...")
	archive, err := DownloadLatest(func(current, total int64) {
		if total > 0 {
			pct := float64(current) / float64(total) * 100
			fmt.Printf("\r下载进度: %.1f%%", pct)
		}
	})
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(archive) }()
	fmt.Println()

	fmt.Println("正在解压...")
	if err := ExtractArchive(archive); err != nil {
		return err
	}

	fmt.Println("正在创建配置目录...")
	if err := config.EnsureDir(); err != nil {
		return err
	}

	fmt.Println("正在安装系统服务...")
	svc := service.Detect()
	if svc == nil {
		return fmt.Errorf("未能检测到支持的 init 系统")
	}
	if err := svc.Install(); err != nil {
		return fmt.Errorf("安装服务失败: %w", err)
	}

	fmt.Println("安装完成!")
	return nil
}

func Uninstall() error {
	svc := service.Detect()
	if svc != nil {
		if err := svc.Stop(); err != nil {
			fmt.Printf("警告: 停止服务失败: %v\n", err)
		}
		if err := svc.Uninstall(); err != nil {
			fmt.Printf("警告: 移除服务失败: %v\n", err)
		}
	}

	if err := os.Remove(config.MihomoBinaryPath()); err != nil && !os.IsNotExist(err) {
		fmt.Printf("警告: 删除二进制文件失败: %v\n", err)
	}

	_ = config.RemoveConfigDir()
	fmt.Println("卸载完成")
	return nil
}

func Update() error {
	info := Check()
	if info.Status == StatusNotInstalled {
		return fmt.Errorf("mihomo 未安装，无法更新")
	}

	fmt.Println("正在下载最新版 mihomo...")
	archive, err := DownloadLatest(func(current, total int64) {
		if total > 0 {
			pct := float64(current) / float64(total) * 100
			fmt.Printf("\r下载进度: %.1f%%", pct)
		}
	})
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(archive) }()
	fmt.Println()

	svc := service.Detect()
	if svc != nil {
		_ = svc.Stop()
	}

	if err := ExtractArchive(archive); err != nil {
		return err
	}

	if svc != nil {
		if err := svc.Start(); err != nil {
			return fmt.Errorf("启动服务失败: %w", err)
		}
	}

	fmt.Println("更新完成")
	return nil
}

func ShowLogs(lines int) error {
	svc := service.Detect()
	if svc == nil {
		return fmt.Errorf("未能检测到 init 系统")
	}
	logs, err := svc.Logs(lines)
	if err != nil {
		return err
	}
	fmt.Println(logs)
	return nil
}

func RestartService() error {
	svc := service.Detect()
	if svc == nil {
		return fmt.Errorf("未能检测到 init 系统")
	}
	return svc.Restart()
}

package cli

import (
	"crypto/rand"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func detectPublicIP() string {
	providers := []string{
		"https://api.ipify.org",
		"https://api.ip.sb/ip",
		"https://checkip.amazonaws.com",
	}
	client := &http.Client{Timeout: 5 * time.Second}
	for _, url := range providers {
		resp, err := client.Get(url)
		if err != nil {
			continue
		}
		data, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			continue
		}
		ip := strings.TrimSpace(string(data))
		if net.ParseIP(ip) != nil {
			return ip
		}
	}
	return ""
}

func detectLocalIPs() []string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	var ips []string
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if !ok || ipnet.IP.IsLoopback() || ipnet.IP.To4() == nil {
			continue
		}
		ips = append(ips, ipnet.IP.String())
	}
	return ips
}

func autoDetectServer() string {
	if ip := detectPublicIP(); ip != "" {
		return ip
	}
	locals := detectLocalIPs()
	if len(locals) > 0 {
		return locals[0]
	}
	return ""
}

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func cryptoRandInt(max int) int {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0
	}
	return int(n.Int64())
}

func randomPort() int {
	for i := 0; i < 20; i++ {
		port := cryptoRandInt(50000) + 10000
		addr := fmt.Sprintf("127.0.0.1:%d", port)
		l, err := net.Listen("tcp", addr)
		if err == nil {
			_ = l.Close()
			return port
		}
		time.Sleep(time.Millisecond * 10)
	}
	return 0
}

func randomPortStr() string {
	if p := randomPort(); p > 0 {
		return strconv.Itoa(p)
	}
	return ""
}

func randomPassword(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[cryptoRandInt(len(charset))]
	}
	return string(b)
}



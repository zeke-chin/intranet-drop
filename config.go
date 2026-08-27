package main

import (
	"bufio"
	_ "embed"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

//go:embed VERSION
var versionFile string

var Version = strings.TrimSpace(versionFile)

type Config struct {
	Host       string
	Port       int
	DataDir    string
	DataQuota  int64
	TextLimit  int
	FileExpire int
	FileChunk  int64
	FileLimit  int64
}

func (c Config) Addr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

func (c Config) listenURLs() []string {
	port := strconv.Itoa(c.Port)
	if c.Host == "127.0.0.1" {
		return []string{"http://127.0.0.1:" + port}
	}
	urls := []string{"http://127.0.0.1:" + port}
	ifaces, err := net.Interfaces()
	if err != nil {
		return urls
	}
	seen := map[string]struct{}{"127.0.0.1": {}}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipnet.IP.To4()
			if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			s := ip.String()
			if _, ok := seen[s]; ok {
				continue
			}
			seen[s] = struct{}{}
			urls = append(urls, "http://"+s+":"+port)
		}
	}
	return urls
}

func (c Config) Public() map[string]any {
	return map[string]any{
		"version": Version,
		"text": map[string]any{
			"limit": c.TextLimit,
		},
		"file": map[string]any{
			"expire": c.FileExpire,
			"chunk":  c.FileChunk,
			"limit":  c.FileLimit,
			"quota":  c.DataQuota,
		},
	}
}

func loadConfig() Config {
	loadDotEnv(".env")

	host := env("HOST", "0.0.0.0")
	if host != "127.0.0.1" && host != "0.0.0.0" {
		slog.Warn("HOST 只支持 127.0.0.1 或 0.0.0.0，已回退为 0.0.0.0", "host", host)
		host = "0.0.0.0"
	}

	port := envInt("PORT", 8080)
	if port < 1 || port > 65535 {
		slog.Warn("PORT 无效，已回退为 8080", "port", port)
		port = 8080
	}

	textLimit := envInt("TEXT_LIMIT", 16384)
	if textLimit < 1 {
		textLimit = 16384
	}

	fileExpire := envInt("FILE_EXPIRE", 1)
	if fileExpire < 1 {
		fileExpire = 1
	}
	if fileExpire > 365 {
		slog.Warn("FILE_EXPIRE 单位是天，已截断为 365", "days", fileExpire)
		fileExpire = 365
	}

	fileChunk := envInt64("FILE_CHUNK", 1048576)
	if fileChunk < 1 {
		fileChunk = 1048576
	}
	const maxChunk = 5 << 20
	if fileChunk > maxChunk {
		slog.Warn("FILE_CHUNK 不能超过 5 MB，已截断", "chunk", fileChunk)
		fileChunk = maxChunk
	}

	fileLimit := envInt64("FILE_LIMIT", 104857600)
	if fileLimit < 1 {
		fileLimit = 104857600
	}

	dataQuota := parseSize(env("DATA_QUOTA", "1G"), 1<<30)
	if dataQuota < 1 {
		dataQuota = 1 << 30
	}
	if fileLimit > dataQuota {
		slog.Warn("FILE_LIMIT 大于 DATA_QUOTA，单文件可能直接撑满限额", "file_limit", fileLimit, "data_quota", dataQuota)
	}

	return Config{
		Host:       host,
		Port:       port,
		DataDir:    env("DATA_DIR", "./data"),
		DataQuota:  dataQuota,
		TextLimit:  textLimit,
		FileExpire: fileExpire,
		FileChunk:  fileChunk,
		FileLimit:  fileLimit,
	}
}

func parseSize(s string, def int64) int64 {
	s = strings.ReplaceAll(strings.TrimSpace(s), " ", "")
	if s == "" {
		return def
	}
	t := strings.ToUpper(s)
	mult := int64(1)
	switch {
	case strings.HasSuffix(t, "GB"):
		mult, t = 1<<30, strings.TrimSuffix(t, "GB")
	case strings.HasSuffix(t, "G"):
		mult, t = 1<<30, strings.TrimSuffix(t, "G")
	case strings.HasSuffix(t, "MB"):
		mult, t = 1<<20, strings.TrimSuffix(t, "MB")
	case strings.HasSuffix(t, "M"):
		mult, t = 1<<20, strings.TrimSuffix(t, "M")
	case strings.HasSuffix(t, "KB"):
		mult, t = 1<<10, strings.TrimSuffix(t, "KB")
	case strings.HasSuffix(t, "K"):
		mult, t = 1<<10, strings.TrimSuffix(t, "K")
	case strings.HasSuffix(t, "B"):
		t = strings.TrimSuffix(t, "B")
	}
	n, err := strconv.ParseFloat(t, 64)
	if err != nil || n < 1 {
		return def
	}
	v := int64(n * float64(mult))
	if v < 1 {
		return def
	}
	return v
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		val = strings.TrimSpace(val)
		if len(val) >= 2 {
			if q := val[0]; (q == '"' || q == '\'') && val[len(val)-1] == q {
				val = val[1 : len(val)-1]
			}
		}
		_ = os.Setenv(key, val)
	}
}

func env(k, d string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return d
}

func envInt(k string, d int) int {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return d
}

func envInt64(k string, d int64) int64 {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return d
}

func fmtSize(n int64) string {
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case n >= gb:
		return fmt.Sprintf("%.2f GB", float64(n)/float64(gb))
	case n >= mb:
		return fmt.Sprintf("%.2f MB", float64(n)/float64(mb))
	case n >= kb:
		return fmt.Sprintf("%.2f KB", float64(n)/float64(kb))
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func runeLen(s string) int {
	return utf8.RuneCountInString(s)
}

package browser

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// allowedHosts are the only sites the browser may reach. Every other host
// (Chrome updates, Google, error reporters) is sent to a dead local port, so
// it fails on this machine and never opens a connection through the VPN.
var allowedHosts = []string{
	"xiaohongshu.com", "xhscdn.com", "xhslink.com",
	"rednote.com", "rednotecdn.com", "rnote.com",
}

// pacURL builds a proxy script that sends allowedHosts through the given
// socks5 proxy and everything else to a dead local port.
func pacURL(proxy string) (string, error) {
	u, err := url.Parse(proxy)
	if err != nil || u.Host == "" || !strings.HasPrefix(u.Scheme, "socks5") {
		return "", fmt.Errorf("proxy must be socks5://host:port without a password: %q", proxy)
	}
	if u.User != nil {
		return "", fmt.Errorf("chrome cannot use a socks5 proxy with a password; use the local relay")
	}
	var checks []string
	for _, h := range allowedHosts {
		checks = append(checks, fmt.Sprintf(`host == %q || dnsDomainIs(host, ".%s")`, h, h))
	}
	pac := fmt.Sprintf(`function FindProxyForURL(url, host) {
  if (%s) return "SOCKS5 %s";
  return "PROXY 127.0.0.1:9";
}`, strings.Join(checks, " || "), u.Host)
	return "data:application/x-javascript-config;base64," + base64.StdEncoding.EncodeToString([]byte(pac)), nil
}

// quietFlags turns off Chrome's own background traffic.
func quietFlags() map[string]string {
	return map[string]string{
		"fingerprint-brand":                      "Chrome",
		"disable-background-networking":          "",
		"disable-component-update":               "",
		"disable-sync":                           "",
		"disable-domain-reliability":             "",
		"disable-client-side-phishing-detection": "",
		"disable-default-apps":                   "",
		"no-pings":                               "",
		"metrics-recording-only":                 "",
		"disable-features":                       "OptimizationHints,OptimizationGuideModelDownloading,Translate,MediaRouter,AutofillServerCommunication",
	}
}

// Launch limit: at most maxLaunches browser starts per launchWindow across
// the server and the login helpers. Set XHS_ALLOW_LAUNCH=1 to override.
const (
	maxLaunches  = 3
	launchWindow = time.Hour
)

func launchLogPath() string {
	if p := os.Getenv("XHS_LAUNCH_LOG"); p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local/share/xiaohongshu-mcp/browser-launches.log")
}

func guardLaunch() error {
	path := launchLogPath()
	now := time.Now()
	var recent []string
	if data, err := os.ReadFile(path); err == nil {
		for _, line := range strings.Fields(string(data)) {
			ts, err := strconv.ParseInt(line, 10, 64)
			if err == nil && now.Sub(time.Unix(ts, 0)) < launchWindow {
				recent = append(recent, line)
			}
		}
	}
	if len(recent) >= maxLaunches && os.Getenv("XHS_ALLOW_LAUNCH") != "1" {
		return fmt.Errorf("browser launch limit reached: %d starts in the last hour; stop and check before retrying (XHS_ALLOW_LAUNCH=1 overrides)", len(recent))
	}
	recent = append(recent, strconv.FormatInt(now.Unix(), 10))
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	return os.WriteFile(path, []byte(strings.Join(recent, "\n")+"\n"), 0o600)
}

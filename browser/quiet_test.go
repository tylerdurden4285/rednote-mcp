package browser

import (
	"encoding/base64"
	"path/filepath"
	"strings"
	"testing"
)

func TestGuardLaunchStopsAfterLimit(t *testing.T) {
	t.Setenv("XHS_LAUNCH_LOG", filepath.Join(t.TempDir(), "launches.log"))
	t.Setenv("XHS_ALLOW_LAUNCH", "")
	for i := 0; i < maxLaunches; i++ {
		if err := guardLaunch(); err != nil {
			t.Fatalf("launch %d refused: %v", i+1, err)
		}
	}
	if err := guardLaunch(); err == nil {
		t.Fatal("launch past the limit was allowed")
	}
	t.Setenv("XHS_ALLOW_LAUNCH", "1")
	if err := guardLaunch(); err != nil {
		t.Fatalf("override refused: %v", err)
	}
}

func TestPacURLRoutesOnlyRedNote(t *testing.T) {
	u, err := pacURL("socks5://127.0.0.1:1081")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := base64.StdEncoding.DecodeString(strings.SplitN(u, ",", 2)[1])
	pac := string(raw)
	for _, want := range []string{`SOCKS5 127.0.0.1:1081`, `PROXY 127.0.0.1:9`, `dnsDomainIs(host, ".xiaohongshu.com")`} {
		if !strings.Contains(pac, want) {
			t.Errorf("pac missing %q", want)
		}
	}
	if _, err := pacURL("socks5://user:pw@host:1080"); err == nil {
		t.Error("proxy with password was accepted")
	}
}

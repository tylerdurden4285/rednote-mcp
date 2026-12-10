package xiaohongshu

import "testing"

func TestSiteURLFollowsCreatorHost(t *testing.T) {
	for host, want := range map[string]string{
		"":                        "https://www.xiaohongshu.com",
		"creator.xiaohongshu.com": "https://www.xiaohongshu.com",
		"creator.rednote.com":     "https://www.rednote.com",
	} {
		t.Setenv("XHS_CREATOR_HOST", host)
		if got := siteURL(); got != want {
			t.Errorf("siteURL() with %q = %q, want %q", host, got, want)
		}
	}
}

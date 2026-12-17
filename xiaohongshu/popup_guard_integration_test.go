//go:build integration

package xiaohongshu

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"github.com/stretchr/testify/require"
)

// 发布页上的 Cookie 弹窗和全屏灰色遮罩挡住 TAB 时，仍然要切到上传图文。
func TestPublishTabSurvivesPopups(t *testing.T) {
	b := newSearchFixtureBrowser(t)

	tabs := `
<div class="creator-tab">上传视频</div>
<div class="creator-tab">上传图文</div>
<div class="upload-content"><input class="upload-input" type="file" accept="video/*"></div>`
	switcher := `
<script>
let ignoreFirst = %s;
document.addEventListener('click', event => {
  if (!event.target.matches('.creator-tab')) return;
  if (ignoreFirst) { ignoreFirst = false; return; } // 第一次点击被页面吞掉
  document.querySelector('input[type=file]').accept =
    event.target.textContent === '上传图文' ? 'image/*' : 'video/*';
});
</script>`
	banner := `
<div class="mask" style="position:fixed;inset:0;background:rgba(0,0,0,.4);z-index:50"></div>
<div class="cookie" style="position:fixed;right:10px;bottom:10px;z-index:60;background:#fff">
  <button>接受所有 Cookie</button><button id="reject">拒绝可选 Cookie</button>
</div>
<script>document.getElementById('reject').onclick = () => {
  document.querySelector('.cookie').remove(); document.querySelector('.mask').remove();
};</script>`
	deadButton := `
<div class="mask" style="position:fixed;inset:0;background:rgba(0,0,0,.4);z-index:50"></div>
<div class="cookie" style="position:fixed;right:10px;bottom:10px;z-index:60;background:#fff">
  <span>拒绝可选 Cookie</span>
</div>`

	cases := []struct{ name, body string }{
		{"Cookie 弹窗和遮罩", tabs + banner + fmt.Sprintf(switcher, "false")},
		{"拒绝按钮无效，只能摘掉", tabs + deadButton + fmt.Sprintf(switcher, "false")},
		{"第一次点击 TAB 被吞掉", tabs + fmt.Sprintf(switcher, "true")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			page := openFixturePublishPage(t, b, tc.body)
			probe := page.Timeout(20 * time.Second)
			defer probe.CancelTimeout()
			action, err := NewPublishImageAction(probe)
			require.NoError(t, err)
			accept, ok := uploadPanelAccept(action.page)
			require.True(t, ok)
			require.Equal(t, "image/*", accept)
		})
	}
}

// 上传入口仍是视频入口时，上传图片要立刻报错，而不是等 180 秒。
func TestUploadImagesRejectsVideoInput(t *testing.T) {
	b := newSearchFixtureBrowser(t)
	page := openFixturePublishPage(t, b,
		`<div class="upload-content"><input class="upload-input" type="file" accept=".mp4,.mov"></div>`)
	require.NoError(t, page.Navigate(urlOfPublic))
	require.NoError(t, page.WaitLoad())

	img := filepath.Join(t.TempDir(), "card.png")
	require.NoError(t, os.WriteFile(img, []byte("png"), 0o600))
	start := time.Now()
	err := uploadImages(page.Timeout(20*time.Second), []string{img})
	require.ErrorContains(t, err, "上传入口不收图片")
	require.Less(t, time.Since(start), 10*time.Second)
}

func openFixturePublishPage(t *testing.T, b *rod.Browser, body string) *rod.Page {
	t.Helper()
	page := b.MustPage("")
	t.Cleanup(func() { _ = page.Close() })
	require.NoError(t, page.SetViewport(&proto.EmulationSetDeviceMetricsOverride{Width: 1280, Height: 800}))
	router := page.HijackRequests()
	router.MustAdd("*", func(h *rod.Hijack) {
		h.Response.SetHeader("Content-Type", "text/html; charset=utf-8")
		h.Response.SetBody("<!doctype html><meta charset=utf-8><body>" + body)
	})
	go router.Run()
	t.Cleanup(func() { _ = router.Stop() })
	return page
}

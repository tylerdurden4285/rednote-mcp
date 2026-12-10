// creatorlogin opens a visible browser on the RedNote creator site, waits for a
// manual login, then saves the browser cookies to the shared session file.
package main

import (
	"encoding/json"
	"flag"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"github.com/sirupsen/logrus"
	"github.com/xpzouying/xiaohongshu-mcp/browser"
	"github.com/xpzouying/xiaohongshu-mcp/configs"
	"github.com/xpzouying/xiaohongshu-mcp/cookies"
	"github.com/xpzouying/xiaohongshu-mcp/xiaohongshu"
)

func main() {
	wait := flag.Duration("wait", 10*time.Minute, "how long to wait for the login")
	shot := flag.String("shot", "", "save a screenshot of the page here every loop (for remote QR scans)")
	flag.Parse()

	store := cookies.NewLoadCookie(cookies.GetCookiesFilePath())
	b := browser.NewBrowser(false,
		browser.WithFingerprintSeed(configs.ResolveFingerprintSeed(store)),
		browser.WithProxy(configs.ProxyFromEnv()),
	)
	defer b.Close()

	page := b.NewPage()
	defer page.Close()
	host := xiaohongshu.CreatorHost()
	page.MustNavigate("https://" + host + "/publish/publish?source=official")
	logrus.Info("creator site opened; waiting for login")

	deadline := time.Now().Add(*wait)
	for time.Now().Before(deadline) {
		time.Sleep(2 * time.Second)
		dismissCookieBanner(page)
		if *shot != "" && onSMSLogin(page) {
			// Switch the SMS login box to its QR code tab via the corner icon.
			if err := page.Mouse.MoveTo(proto.Point{X: 1158, Y: 250}); err == nil {
				_ = page.Mouse.Click(proto.InputMouseButtonLeft, 1)
			}
			time.Sleep(time.Second)
		}
		if *shot != "" {
			if img, err := page.Screenshot(false, nil); err == nil {
				_ = os.WriteFile(*shot, img, 0600)
			}
		}
		info, err := page.Info()
		if err != nil {
			continue
		}
		u, err := url.Parse(info.URL)
		if err != nil || u.Hostname() != host {
			continue
		}
		if strings.HasPrefix(u.Path, "/publish") && hasUploadPanel(page) {
			time.Sleep(3 * time.Second)
			cks, err := page.Browser().GetCookies()
			if err != nil {
				logrus.Fatalf("read cookies: %v", err)
			}
			data, _ := json.Marshal(cks)
			if err := store.SaveCookies(data); err != nil {
				logrus.Fatalf("save cookies: %v", err)
			}
			logrus.Infof("creator login saved (%d cookies)", len(cks))
			return
		}
	}
	logrus.Fatal("timed out waiting for creator login")
}

// hasUploadPanel reports whether the logged-in publish page shows its upload area.
func hasUploadPanel(page *rod.Page) bool {
	found, panel, err := page.Has("div.upload-content")
	if err != nil || !found {
		return false
	}
	if visible, err := panel.Visible(); err != nil || !visible {
		return false
	}
	found, _, err = panel.Has("input[type=file]")
	return err == nil && found
}

// onSMSLogin reports whether the login box still shows the SMS form.
func onSMSLogin(page *rod.Page) bool {
	res, err := page.Eval(`() => document.body.innerText.includes("短信登录") && !document.body.innerText.includes("请稍候")`)
	return err == nil && res.Value.Bool()
}

// dismissCookieBanner declines optional cookies on the international site's banner.
func dismissCookieBanner(page *rod.Page) {
	_, _ = page.Eval(`() => { for (const b of document.querySelectorAll("button, div[role=button], span")) { if (b.innerText && b.innerText.trim() === "拒绝可选 Cookie") { b.click(); return true } } return false }`)
}

package xiaohongshu

import (
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/sirupsen/logrus"
	"github.com/xpzouying/xiaohongshu-mcp/humanize"
)

// cookieRejectLabels 是 Cookie 弹窗里“只用必要 Cookie”的按钮文字，中英文界面都覆盖。
var cookieRejectLabels = []string{
	"拒绝可选 Cookie",
	"拒绝可选Cookie",
	"Reject optional cookies",
	"Reject Optional Cookies",
	"Reject non-essential cookies",
}

// clearBlockingOverlays 关掉发布页上会挡住点击的弹窗和遮罩：先点 Cookie 弹窗的拒绝按钮，
// 点不动就摘掉弹窗节点，再摘掉铺满整个窗口的固定遮罩。返回是否处理了任何东西。
// 只在切换 TAB 和上传图片前调用；编辑阶段有合法的弹窗（商品、原创声明），不能乱摘。
func clearBlockingOverlays(page *rod.Page) bool {
	acted := closeCookieBanner(page)
	if removeFullScreenMasks(page) {
		acted = true
	}
	return acted
}

func closeCookieBanner(page *rod.Page) bool {
	for _, label := range cookieRejectLabels {
		buttons, err := page.ElementsX(`//*[normalize-space(text())="` + label + `"]`)
		if err != nil || len(buttons) == 0 {
			continue
		}
		button := buttons[0]
		if visible, err := button.Visible(); err != nil || !visible {
			continue
		}
		if err := humanize.Click(button); err == nil {
			logrus.Infof("已关闭 Cookie 弹窗（%s）", label)
			time.Sleep(time.Second) // 技术等待：等弹窗收起
			return true
		} else {
			logrus.Warnf("点击 Cookie 弹窗按钮失败，改为移除弹窗: %v", err)
		}
		if removeFixedAncestor(button) {
			logrus.Warn("已移除 Cookie 弹窗节点")
			return true
		}
	}
	return false
}

// removeFixedAncestor 摘掉元素所在的固定/绝对定位容器（弹窗本体）。
func removeFixedAncestor(elem *rod.Element) bool {
	res, err := elem.Eval(`() => {
		let t = this;
		while (t && t !== document.body) {
			const pos = getComputedStyle(t).position;
			if (pos === 'fixed' || pos === 'absolute') { t.remove(); return true; }
			t = t.parentElement;
		}
		return false;
	}`)
	return err == nil && res.Value.Bool()
}

// removeFullScreenMasks 摘掉铺满窗口、却不含任何可操作控件的固定定位遮罩（半透明灰层）。
// 带按钮或输入框的层是真正的弹窗，保留给上面的按钮逻辑处理。
func removeFullScreenMasks(page *rod.Page) bool {
	res, err := page.Eval(`() => {
		const vw = window.innerWidth, vh = window.innerHeight;
		let removed = 0;
		for (const el of Array.from(document.body.querySelectorAll('*'))) {
			if (!el.isConnected) continue;
			const cs = getComputedStyle(el);
			if (cs.position !== 'fixed' || cs.display === 'none' || cs.visibility === 'hidden') continue;
			if (cs.pointerEvents === 'none' && parseFloat(cs.opacity) === 0) continue;
			const r = el.getBoundingClientRect();
			if (r.width < vw * 0.9 || r.height < vh * 0.9) continue;
			if (el.querySelector('input, textarea, button, [contenteditable="true"], .creator-tab, .upload-content')) continue;
			el.remove();
			removed++;
		}
		return removed;
	}`)
	if err != nil {
		return false
	}
	if n := res.Value.Int(); n > 0 {
		logrus.Warnf("已移除 %d 个全屏遮罩", n)
		return true
	}
	return false
}

// uploadPanelAccept 返回当前可见上传区里文件输入框的 accept 属性。
func uploadPanelAccept(page *rod.Page) (string, bool) {
	panels, err := page.Elements("div.upload-content")
	if err != nil {
		return "", false
	}
	for _, panel := range panels {
		if visible, err := panel.Visible(); err != nil || !visible {
			continue
		}
		has, input, err := panel.Has("input[type=file]")
		if err != nil || !has {
			continue
		}
		accept, err := input.Attribute("accept")
		if err != nil || accept == nil {
			return "", true
		}
		return *accept, true
	}
	return "", false
}

// panelMatchesTab 判断当前上传区是否已经是目标 TAB 的上传区。
// 读不到 accept 时无法判断，按已切换处理，避免页面改版后永远卡住。
func panelMatchesTab(page *rod.Page, tabname string) bool {
	accept, found := uploadPanelAccept(page)
	if !found {
		return false
	}
	if strings.TrimSpace(accept) == "" {
		return true
	}
	if tabname == "上传图文" {
		return acceptsImage(accept)
	}
	return !acceptsImage(accept) || strings.Contains(strings.ToLower(accept), "video")
}

// waitPanelMatchesTab 等最多 wait，直到上传区切换到目标 TAB。
func waitPanelMatchesTab(page *rod.Page, tabname string, wait time.Duration) bool {
	deadline := time.Now().Add(wait)
	for {
		if panelMatchesTab(page, tabname) {
			return true
		}
		if time.Now().After(deadline) || page.GetContext().Err() != nil {
			return false
		}
		time.Sleep(200 * time.Millisecond)
	}
}

package xiaohongshu

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"
	"github.com/xpzouying/xiaohongshu-mcp/humanize"
)

// NoteManagerAction 创作者中心「笔记管理」页面的操作。
type NoteManagerAction struct {
	page *rod.Page
}

func NewNoteManagerAction(page *rod.Page) *NoteManagerAction {
	return &NoteManagerAction{page: page}
}

func noteManagerURL() string {
	return "https://" + CreatorHost() + "/new/note-manager"
}

// dismissNoise 关掉 Cookie 横幅和常见的推广/引导弹层。
func dismissNoise(page *rod.Page) {
	_, _ = page.Eval(`() => {
		const labels = ['拒绝可选 Cookie', 'Reject optional', 'Reject all', '我知道了', '知道了', 'Got it', 'Skip', '跳过', '暂不', 'Not now'];
		const btns = Array.from(document.querySelectorAll('button, [role=button], .d-button, span, div'))
			.filter(e => e.children.length === 0 || e.tagName === 'BUTTON');
		for (const t of labels) {
			const b = btns.find(e => (e.innerText || '').trim().startsWith(t));
			if (b) { b.click(); }
		}
		document.querySelectorAll('[class*=cookie],[id*=cookie],[class*=Cookie]').forEach(e => {
			if (getComputedStyle(e).position === 'fixed') e.remove();
		});
	}`)
}

func (a *NoteManagerAction) open(ctx context.Context) (*rod.Page, error) {
	page := a.page.Context(ctx).Timeout(150 * time.Second)
	if err := page.Navigate(noteManagerURL()); err != nil {
		return nil, err
	}
	_ = page.WaitLoad()
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		dismissNoise(page)
		if els, err := page.Elements(".note-card"); err == nil && len(els) > 0 {
			time.Sleep(time.Second)
			dismissNoise(page)
			return page, nil
		}
		time.Sleep(time.Second)
	}
	return nil, fmt.Errorf("笔记管理页没有加载出笔记列表")
}

// NoteManageResult 删除/编辑笔记的结果。
type NoteManageResult struct {
	Action string `json:"action"`
	Title  string `json:"title"`
	NoteID string `json:"note_id,omitempty"`
	Status string `json:"status"`
}

// cardCount 返回标题完全一致的卡片数量。
func cardCount(page *rod.Page, title string) (int, error) {
	r, err := page.Eval(`(t) => Array.from(document.querySelectorAll('.note-card')).filter(c => (c.querySelector('.note-card__title')||{}).innerText === t).length`, title)
	if err != nil {
		return 0, err
	}
	return r.Value.Int(), nil
}

// clickCardButton 点击标题完全一致的那张卡片上的按钮。kind: del 或 edit。
func clickCardButton(page *rod.Page, title, kind string) error {
	r, err := page.Eval(`(t, kind) => {
		const cards = Array.from(document.querySelectorAll('.note-card')).filter(c => (c.querySelector('.note-card__title')||{}).innerText === t);
		if (cards.length !== 1) return 'count=' + cards.length;
		const c = cards[0];
		c.scrollIntoView({block: 'center'});
		let b;
		if (kind === 'del') b = c.querySelector('.note-card__action-btn--del');
		// 按铅笔图标识别编辑按钮：审核中的笔记按钮数量更少，不能按序号取。
		else b = Array.from(c.querySelectorAll('.note-card__action-btn')).find(x => Array.from(x.querySelectorAll('path')).some(p => (p.getAttribute('d') || '').startsWith('M16.1917 17.4916')));
		if (!b) return 'nobutton';
		b.click();
		return 'ok';
	}`, title, kind)
	if err != nil {
		return err
	}
	if v := r.Value.String(); v != "ok" {
		if strings.HasPrefix(v, "count=") {
			return fmt.Errorf("需要恰好一篇标题为《%s》的笔记，页面上找到 %s", title, strings.TrimPrefix(v, "count="))
		}
		return fmt.Errorf("找不到按钮: %s", v)
	}
	return nil
}

// Delete 删除标题完全一致且唯一的笔记。
func (a *NoteManagerAction) Delete(ctx context.Context, title string) (*NoteManageResult, error) {
	if strings.TrimSpace(title) == "" {
		return nil, fmt.Errorf("title 不能为空")
	}
	page, err := a.open(ctx)
	if err != nil {
		return nil, err
	}
	before, err := cardCount(page, title)
	if err != nil {
		return nil, err
	}
	if err := clickCardButton(page, title, "del"); err != nil {
		return nil, err
	}
	// 确认框弹出时间不固定，最多等 15 秒。
	const confirmJS = `() => {
		const dlg = Array.from(document.querySelectorAll('.d-modal,[role=dialog],[class*=modal]')).filter(e => e.offsetParent !== null);
		for (const d of dlg) {
			const b = Array.from(d.querySelectorAll('button,.d-button,span,div')).find(e => ['确定','确认','删除','Confirm','Delete','OK'].includes((e.innerText||'').trim()) && e.children.length === 0);
			if (b) { b.click(); return 'confirmed: ' + (d.innerText||'').slice(0,80); }
		}
		return 'nodialog';
	}`
	r, err := page.Eval(confirmJS)
	for i := 0; i < 30 && err == nil && r.Value.String() == "nodialog"; i++ {
		time.Sleep(500 * time.Millisecond)
		r, err = page.Eval(confirmJS)
	}
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(r.Value.String(), "nodialog") {
		return nil, fmt.Errorf("没有出现删除确认框")
	}
	time.Sleep(3 * time.Second)
	page2, err := a.open(ctx)
	if err != nil {
		return nil, err
	}
	after, err := cardCount(page2, title)
	if err != nil {
		return nil, err
	}
	if after >= before {
		return nil, fmt.Errorf("点了确认但笔记仍在列表里（删除前 %d 篇，删除后 %d 篇）", before, after)
	}
	return &NoteManageResult{Action: "delete", Title: title, Status: "已删除"}, nil
}

func replaceText(ctx context.Context, page *rod.Page, elem *rod.Element, text string) error {
	if err := elem.Click("left", 1); err != nil {
		return err
	}
	if err := page.KeyActions().Press(input.ControlLeft).Type('a').Release(input.ControlLeft).Do(); err != nil {
		return err
	}
	if err := page.Keyboard.Type(input.Backspace); err != nil {
		return err
	}
	return humanize.Type(ctx, elem, text)
}

// Edit 修改标题完全一致且唯一的笔记的标题、正文和可见范围。空参数表示不改。
func (a *NoteManagerAction) Edit(ctx context.Context, title, newTitle, newContent, visibility string) (*NoteManageResult, error) {
	if newTitle == "" && newContent == "" && visibility == "" {
		return nil, fmt.Errorf("new_title、new_content、visibility 至少要给一个")
	}
	if visibility != "" && !validVisibility(visibility) {
		return nil, fmt.Errorf("不支持的可见范围: %s，支持: 公开可见、仅自己可见、仅互关好友可见", visibility)
	}
	ctx, cancel := context.WithTimeout(ctx, 150*time.Second)
	defer cancel()
	page, err := a.open(ctx)
	if err != nil {
		return nil, err
	}
	go page.EachEvent(func(e *proto.PageJavascriptDialogOpening) {
		slog.Info("页面弹出对话框，自动确认", "type", e.Type, "message", e.Message)
		_ = proto.PageHandleJavaScriptDialog{Accept: true}.Call(page)
	})()
	if err := clickCardButton(page, title, "edit"); err != nil {
		return nil, err
	}
	var info *proto.TargetTargetInfo
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		if i, e := page.Info(); e == nil && strings.Contains(i.URL, "/publish/update") {
			info = i
			break
		}
		time.Sleep(time.Second)
	}
	if info == nil {
		return nil, fmt.Errorf("没有进入编辑页")
	}
	noteID := ""
	if idx := strings.Index(info.URL, "id="); idx >= 0 {
		noteID = strings.SplitN(info.URL[idx+3:], "&", 2)[0]
	}
	titleElem, err := page.Timeout(90 * time.Second).Element("div.d-input input")
	if err != nil {
		return nil, fmt.Errorf("编辑页没有标题输入框: %w", err)
	}
	time.Sleep(2 * time.Second)
	dismissNoise(page)
	closeFeatureGuide(page)
	if newTitle != "" {
		if err := replaceText(ctx, page, titleElem, newTitle); err != nil {
			return nil, fmt.Errorf("修改标题失败: %w", err)
		}
		if err := checkTitleMaxLength(page); err != nil {
			return nil, err
		}
	}
	if newContent != "" {
		contentElem, err := getContentElement(page, contentElemTimeout)
		if err != nil {
			return nil, err
		}
		if err := replaceText(ctx, page, contentElem, newContent); err != nil {
			return nil, fmt.Errorf("修改正文失败: %w", err)
		}
		if err := checkContentMaxLength(page); err != nil {
			return nil, err
		}
	}
	if visibility != "" {
		if err := selectVisibility(page, visibility); err != nil {
			return nil, err
		}
	}
	humanize.Delay(ctx, humanize.AfterType)
	// 编辑页只有一个居中的发布按钮。
	if err := clickPublishButtonAt(page, 0.5); err != nil {
		return nil, err
	}
	deadline = time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if i, e := page.Info(); e == nil && !strings.Contains(i.URL, "/publish/update") {
			final := title
			if newTitle != "" {
				final = newTitle
			}
			return &NoteManageResult{Action: "edit", Title: final, NoteID: noteID, Status: "已提交修改"}, nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	if r, e := page.Eval(`() => Array.from(document.querySelectorAll('.d-toast,.toast,[class*=toast],[class*=error],[class*=tip]')).map(x=>x.innerText).join(' | ')`); e == nil {
		slog.Warn("编辑页提示", "text", r.Value.String())
	}
	return nil, fmt.Errorf("点了更新但没有离开编辑页，可能校验未过")
}

// MyNote 笔记管理页上的一篇自己的笔记。
type MyNote struct {
	NoteID string `json:"note_id,omitempty"`
	Title  string `json:"title"`
	Info   string `json:"info,omitempty"`
}

// List 列出自己的笔记；keyword 非空时按标题或卡片文字过滤（不区分大小写）。
func (a *NoteManagerAction) List(ctx context.Context, keyword string) ([]MyNote, error) {
	page, err := a.open(ctx)
	if err != nil {
		return nil, err
	}
	// 列表是滚动加载的：一直滚到卡片数量连续三次不再增加。
	last, same := 0, 0
	for i := 0; i < 40 && same < 3; i++ {
		r, err := page.Eval(`() => {
			const c = document.querySelectorAll('.note-card');
			if (c.length) c[c.length - 1].scrollIntoView({block: 'end'});
			return c.length;
		}`)
		if err != nil {
			return nil, err
		}
		if n := r.Value.Int(); n == last {
			same++
		} else {
			last, same = n, 0
		}
		time.Sleep(1200 * time.Millisecond)
	}
	r, err := page.Eval(`(k) => Array.from(document.querySelectorAll('.note-card')).map(c => {
		let id = '';
		try { id = JSON.parse(c.getAttribute('data-impression')).noteTarget.value.noteId; } catch (e) {}
		return {
			note_id: id,
			title: (c.querySelector('.note-card__title') || {}).innerText || '',
			info: ((c.querySelector('.note-card__body') || c).innerText || '').replace(/\s+/g, ' ').trim(),
		};
	}).filter(n => !k || (n.title + ' ' + n.info).toLowerCase().includes(k.toLowerCase()))`, strings.TrimSpace(keyword))
	if err != nil {
		return nil, err
	}
	notes := []MyNote{}
	if err := r.Value.Unmarshal(&notes); err != nil {
		return nil, err
	}
	return notes, nil
}

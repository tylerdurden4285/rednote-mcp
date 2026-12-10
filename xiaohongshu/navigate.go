package xiaohongshu

import (
	"context"
	"fmt"
	"time"

	"github.com/go-rod/rod"
	"github.com/xpzouying/xiaohongshu-mcp/humanize"
)

type NavigateAction struct {
	page *rod.Page
}

func NewNavigate(page *rod.Page) *NavigateAction {
	return &NavigateAction{page: page}
}

func (n *NavigateAction) ToExplorePage(ctx context.Context) error {
	page := n.page.Context(ctx).Timeout(60 * time.Second) // 加超时保护，避免 MustNavigate/MustWaitStable 无限挂

	page.MustNavigate(siteURL() + "/explore").
		MustWaitLoad().
		MustElement(`div#app`)

	return nil
}

// profileLinkSelector is the sidebar "我" entry. The sidebar also holds a "我"
// entry without a profile address, and the real one appears only after the
// signed-in user has loaded.
const profileLinkSelector = `div.main-container li.user.side-bar-component a.link-wrapper[href^="/user/profile"]`

func (n *NavigateAction) ToProfilePage(ctx context.Context) error {
	page := n.page.Context(ctx).Timeout(60 * time.Second) // 加超时保护，避免 MustNavigate/MustWaitStable 无限挂

	// First navigate to explore page
	if err := n.ToExplorePage(ctx); err != nil {
		return err
	}

	profileLink, err := page.Element(profileLinkSelector)
	if err != nil {
		return fmt.Errorf("侧边栏未出现个人主页入口（可能未登录）profile link not found: %w", err)
	}
	if err := profileLink.WaitVisible(); err != nil {
		return fmt.Errorf("个人主页入口不可见 profile link not visible: %w", err)
	}
	humanize.Delay(ctx, humanize.BeforeClick)
	if err := humanize.Click(profileLink); err != nil {
		return err
	}

	// The click changes the page without a reload, so wait for the profile data.
	if err := page.Wait(rod.Eval(`() => {
		const u = window.__INITIAL_STATE__ && window.__INITIAL_STATE__.user;
		const d = u && u.userPageData;
		const v = d && (d.value !== undefined ? d.value : d._value);
		return location.pathname.startsWith('/user/profile') && !!(v && v.basicInfo && v.basicInfo.nickname);
	}`)); err != nil {
		return fmt.Errorf("个人主页数据未加载 profile did not load: %w", err)
	}

	return nil
}

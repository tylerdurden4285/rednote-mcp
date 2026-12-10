package xiaohongshu

import (
	"context"
	"fmt"
	"time"

	"github.com/go-rod/rod"
	"github.com/sirupsen/logrus"
	"github.com/xpzouying/xiaohongshu-mcp/humanize"
)

// DeleteComment removes one comment, found by its ID. The website offers this
// for your own comments; it has no way to edit a comment.
func (f *CommentFeedAction) DeleteComment(ctx context.Context, feedID, xsecToken, commentID string) error {
	return withDebugFiles(f.page, func() error {
		return f.deleteComment(ctx, feedID, xsecToken, commentID)
	})
}

func (f *CommentFeedAction) deleteComment(ctx context.Context, feedID, xsecToken, commentID string) error {
	page := f.page.Timeout(5 * time.Minute)
	url := makeFeedDetailURL(feedID, xsecToken)

	if err := openFeedPage(ctx, page, url); err != nil {
		return err
	}
	comment, err := findCommentElement(ctx, page, commentID, "")
	if err != nil {
		return fmt.Errorf("无法找到评论 comment not found: %w", err)
	}
	// findCommentElement 返回的元素带着查找时的短超时，换回页面的超时
	comment = comment.Context(page.GetContext())
	if err := comment.ScrollIntoView(); err != nil {
		return fmt.Errorf("无法滚动到评论: %w", err)
	}
	humanize.Delay(ctx, humanize.BetweenScroll)

	more, err := comment.Timeout(10 * time.Second).Element(".comment-menu .more")
	if err != nil {
		return fmt.Errorf("这条评论没有菜单 comment has no menu: %w", err)
	}
	if err := humanize.Click(more); err != nil {
		return fmt.Errorf("无法打开评论菜单: %w", err)
	}
	humanize.Delay(ctx, humanize.AfterClick)

	if err := clickByText(page, ".menu-item", "^删除评论$"); err != nil {
		return fmt.Errorf("菜单里没有删除评论（只能删除自己的评论）no delete option: %w", err)
	}
	humanize.Delay(ctx, humanize.AfterClick)

	// 确认框："确认删除此评论？" 确认 / 取消
	if err := clickByText(page, "div, button, span", `^\s*确认\s*$`); err != nil {
		return fmt.Errorf("未找到确认按钮 confirm button not found: %w", err)
	}
	humanize.Delay(ctx, humanize.AfterClick)
	time.Sleep(3 * time.Second)

	// 刷新后再查，避免只是页面上暂时消失
	if err := openFeedPage(ctx, page, url); err != nil {
		return err
	}
	scrollToCommentsArea(page)
	time.Sleep(5 * time.Second)
	still, _, err := page.Has("#comment-" + commentID)
	if err != nil {
		return fmt.Errorf("无法确认评论是否已删除: %w", err)
	}
	if still {
		return fmt.Errorf("评论仍然存在 comment is still there: %s", commentID)
	}

	logrus.Infof("评论已删除: %s", commentID)
	return nil
}

func openFeedPage(ctx context.Context, page *rod.Page, url string) error {
	if err := page.Navigate(url); err != nil {
		return fmt.Errorf("打开笔记页面失败: %w", err)
	}
	waitFeedPageReady(page)
	humanize.Delay(ctx, humanize.AfterNavigate)
	return checkPageAccessible(page)
}

func clickByText(page *rod.Page, selector, pattern string) error {
	// 查找和点击共用一个超时；提前取消会让点击拿到已取消的上下文
	elem, err := page.Timeout(30*time.Second).ElementR(selector, pattern)
	if err != nil {
		return err
	}
	return humanize.Click(elem)
}

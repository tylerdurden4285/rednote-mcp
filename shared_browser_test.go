package main

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/xpzouying/headless_browser"
)

func TestIsBrowserTimeout(t *testing.T) {
	cases := []struct {
		in   any
		want bool
	}{
		{nil, false},
		{context.DeadlineExceeded, true},
		{fmt.Errorf("check login status failed: %w", context.DeadlineExceeded), true},
		{errors.New("navigation failed: context deadline exceeded"), true},
		{"check login status failed: context deadline exceeded", true},
		{context.Canceled, false},
		{"login status element not found", false},
		{errors.New("note not found"), false},
	}
	for _, c := range cases {
		if got := isBrowserTimeout(c.in); got != c.want {
			t.Errorf("isBrowserTimeout(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

// fakeBrowsers swaps the browser hooks for counters so no real browser starts.
func fakeBrowsers(t *testing.T) (now *time.Time, closed *[]*headless_browser.Browser, pending *[]func()) {
	t.Helper()
	clock := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	var closedList []*headless_browser.Browser
	var timers []func()
	oldNow, oldClose, oldAfter := nowFunc, closeBrowserFunc, afterFunc
	nowFunc = func() time.Time { return clock }
	closeBrowserFunc = func(b *headless_browser.Browser) { closedList = append(closedList, b) }
	afterFunc = func(_ time.Duration, f func()) { timers = append(timers, f) }
	sharedMu.Lock()
	sharedBrw, lastRetire = nil, time.Time{}
	retiredBrws = map[*headless_browser.Browser]struct{}{}
	sharedMu.Unlock()
	t.Cleanup(func() {
		nowFunc, closeBrowserFunc, afterFunc = oldNow, oldClose, oldAfter
		sharedMu.Lock()
		sharedBrw, lastRetire = nil, time.Time{}
		retiredBrws = map[*headless_browser.Browser]struct{}{}
		sharedMu.Unlock()
	})
	return &clock, &closedList, &timers
}

func TestRetireOnTimeoutSwapsAndClosesLater(t *testing.T) {
	_, closed, timers := fakeBrowsers(t)
	first := &headless_browser.Browser{}
	sharedBrw = first

	retireSharedBrowserOnTimeout("check_login_status", context.DeadlineExceeded)

	if sharedBrw != nil {
		t.Fatal("browser was not retired after a timeout")
	}
	if len(*closed) != 0 {
		t.Fatal("retired browser closed at once; running jobs may still use it")
	}
	if len(*timers) != 1 {
		t.Fatalf("want 1 delayed close, got %d", len(*timers))
	}
	(*timers)[0]()
	if len(*closed) != 1 || (*closed)[0] != first {
		t.Fatal("retired browser was not closed after the delay")
	}
}

func TestRetireIgnoresOtherFailures(t *testing.T) {
	fakeBrowsers(t)
	b := &headless_browser.Browser{}
	sharedBrw = b
	retireSharedBrowserOnTimeout("publish", errors.New("title too long"))
	retireSharedBrowserOnTimeout("publish", nil)
	if sharedBrw != b {
		t.Fatal("browser was retired for a failure that was not a timeout")
	}
}

func TestRetireAtMostOncePerGap(t *testing.T) {
	clock, _, _ := fakeBrowsers(t)
	sharedBrw = &headless_browser.Browser{}
	retireSharedBrowserOnTimeout("a", context.DeadlineExceeded)

	second := &headless_browser.Browser{}
	sharedBrw = second
	*clock = clock.Add(retireGap - time.Minute)
	retireSharedBrowserOnTimeout("b", context.DeadlineExceeded)
	if sharedBrw != second {
		t.Fatal("browser was replaced twice within the gap")
	}

	*clock = clock.Add(2 * time.Minute)
	retireSharedBrowserOnTimeout("c", context.DeadlineExceeded)
	if sharedBrw != nil {
		t.Fatal("browser was not replaced after the gap passed")
	}
}

func TestCloseSharedBrowserClosesRetiredToo(t *testing.T) {
	_, closed, timers := fakeBrowsers(t)
	old := &headless_browser.Browser{}
	sharedBrw = old
	retireSharedBrowserOnTimeout("a", context.DeadlineExceeded)
	current := &headless_browser.Browser{}
	sharedBrw = current

	closeSharedBrowser()
	if len(*closed) != 2 {
		t.Fatalf("want both browsers closed on exit, got %d", len(*closed))
	}
	(*timers)[0]()
	if len(*closed) != 2 {
		t.Fatal("delayed close ran again on a browser already closed at exit")
	}
}

func TestToolFailure(t *testing.T) {
	if toolFailure(&mcp.CallToolResult{}, nil) != nil {
		t.Error("a working call reported a failure")
	}
	r := &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: "failed: context deadline exceeded"}}}
	if !isBrowserTimeout(toolFailure(r, nil)) {
		t.Error("timeout text in a failed tool result was missed")
	}
}

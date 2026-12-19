package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod/lib/proto"
	"github.com/sirupsen/logrus"
	"github.com/xpzouying/headless_browser"
)

// One long-lived browser serves every request, so each action reuses open
// connections through the VPN instead of starting a fresh browser.
var (
	sharedMu  sync.Mutex
	sharedBrw *headless_browser.Browser

	// A browser retired after a timeout keeps running until jobs that already
	// hold it are finished, then closes.
	retiredBrws = map[*headless_browser.Browser]struct{}{}
	lastRetire  time.Time
)

// Timeouts at most once per retireGap swap the browser, so a site that is
// slow for everyone does not start browser after browser (repeated starts
// can get the account restricted).
var (
	retireGap        = 10 * time.Minute
	retiredLifetime  = 15 * time.Minute
	aliveCheckWait   = 15 * time.Second
	newBrowserFunc   = newBrowser
	closeBrowserFunc = closeQuietly
	afterFunc        = func(d time.Duration, f func()) { time.AfterFunc(d, f) }
	nowFunc          = time.Now
)

func sharedBrowser() *headless_browser.Browser {
	sharedMu.Lock()
	defer sharedMu.Unlock()
	if sharedBrw != nil && browserAlive(sharedBrw) {
		return sharedBrw
	}
	if sharedBrw != nil {
		logrus.Warn("shared browser is gone; starting a new one")
		closeBrowserFunc(sharedBrw)
	}
	sharedBrw = newBrowserFunc()
	return sharedBrw
}

// browserAlive gives up after aliveCheckWait: a frozen browser can hang on a
// new tab forever, and that must count as gone.
func browserAlive(b *headless_browser.Browser) bool {
	done := make(chan bool, 1)
	go func() {
		ok := false
		defer func() {
			recover()
			done <- ok
		}()
		page := b.NewPage()
		defer page.Close()
		_, err := proto.BrowserGetVersion{}.Call(page.Browser())
		ok = err == nil
	}()
	select {
	case ok := <-done:
		return ok
	case <-time.After(aliveCheckWait):
		logrus.Warn("shared browser did not answer a health check")
		return false
	}
}

// isBrowserTimeout reports whether a failure came from a page that ran out of
// time. Handlers report failures as errors, panics or plain text.
func isBrowserTimeout(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case error:
		if errors.Is(x, context.DeadlineExceeded) {
			return true
		}
		return strings.Contains(x.Error(), context.DeadlineExceeded.Error())
	case string:
		return strings.Contains(x, context.DeadlineExceeded.Error())
	default:
		return strings.Contains(fmt.Sprint(x), context.DeadlineExceeded.Error())
	}
}

// retireSharedBrowserOnTimeout swaps in a fresh browser for the next request
// when a page timed out. A browser that froze once stays frozen, so without
// this every later call fails until the server restarts.
func retireSharedBrowserOnTimeout(where string, failure any) {
	if !isBrowserTimeout(failure) {
		return
	}
	sharedMu.Lock()
	defer sharedMu.Unlock()
	if sharedBrw == nil {
		return
	}
	now := nowFunc()
	if !lastRetire.IsZero() && now.Sub(lastRetire) < retireGap {
		logrus.Warnf("%s timed out; browser was already replaced at %s, keeping it", where, lastRetire.Format(time.RFC3339))
		return
	}
	old := sharedBrw
	sharedBrw = nil
	lastRetire = now
	retiredBrws[old] = struct{}{}
	logrus.Warnf("%s timed out; the next request gets a fresh browser, the old one closes in %s", where, retiredLifetime)
	afterFunc(retiredLifetime, func() {
		sharedMu.Lock()
		_, still := retiredBrws[old]
		delete(retiredBrws, old)
		sharedMu.Unlock()
		if still {
			closeBrowserFunc(old)
		}
	})
}

func closeQuietly(b *headless_browser.Browser) {
	defer func() { recover() }()
	b.Close()
}

// closeSharedBrowser shuts every browser down on server exit.
func closeSharedBrowser() {
	sharedMu.Lock()
	defer sharedMu.Unlock()
	if sharedBrw != nil {
		closeBrowserFunc(sharedBrw)
		sharedBrw = nil
	}
	for b := range retiredBrws {
		closeBrowserFunc(b)
		delete(retiredBrws, b)
	}
}

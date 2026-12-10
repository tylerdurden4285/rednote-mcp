package main

import (
	"sync"

	"github.com/go-rod/rod/lib/proto"
	"github.com/sirupsen/logrus"
	"github.com/xpzouying/headless_browser"
)

// One long-lived browser serves every request, so each action reuses open
// connections through the VPN instead of starting a fresh browser.
var (
	sharedMu  sync.Mutex
	sharedBrw *headless_browser.Browser
)

func sharedBrowser() *headless_browser.Browser {
	sharedMu.Lock()
	defer sharedMu.Unlock()
	if sharedBrw != nil && browserAlive(sharedBrw) {
		return sharedBrw
	}
	if sharedBrw != nil {
		logrus.Warn("shared browser is gone; starting a new one")
		sharedBrw.Close()
	}
	sharedBrw = newBrowser()
	return sharedBrw
}

func browserAlive(b *headless_browser.Browser) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	page := b.NewPage()
	defer page.Close()
	_, err := proto.BrowserGetVersion{}.Call(page.Browser())
	return err == nil
}

// closeSharedBrowser shuts the shared browser down on server exit.
func closeSharedBrowser() {
	sharedMu.Lock()
	defer sharedMu.Unlock()
	if sharedBrw != nil {
		sharedBrw.Close()
		sharedBrw = nil
	}
}

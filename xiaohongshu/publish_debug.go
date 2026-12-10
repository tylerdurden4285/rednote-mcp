package xiaohongshu

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

const maxTraceLines = 200

// publishTrace records uploads and failed requests during a browser action,
// so a failure can be diagnosed. Query strings and headers are never kept.
type publishTrace struct {
	mu    sync.Mutex
	lines []string
	urls  map[proto.NetworkRequestID]string
	stop  context.CancelFunc
}

func startPublishTrace(page *rod.Page) *publishTrace {
	ctx, cancel := context.WithCancel(page.GetContext())
	t := &publishTrace{urls: map[proto.NetworkRequestID]string{}, stop: cancel}
	wait := page.Context(ctx).EachEvent(
		func(e *proto.NetworkRequestWillBeSent) {
			target := safeURL(e.Request.URL)
			t.mu.Lock()
			t.urls[e.RequestID] = e.Request.Method + " " + target
			t.mu.Unlock()
		},
		func(e *proto.NetworkResponseReceived) {
			t.add(e.RequestID, fmt.Sprintf("status %d", e.Response.Status), e.Response.Status >= 400)
		},
		func(e *proto.NetworkLoadingFailed) {
			t.add(e.RequestID, "failed "+e.ErrorText, true)
		},
	)
	go wait()
	return t
}

// add keeps every non-GET request and every failed one.
func (t *publishTrace) add(id proto.NetworkRequestID, result string, failed bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	req, ok := t.urls[id]
	if !ok || (!failed && len(req) > 4 && req[:4] == "GET ") {
		return
	}
	t.lines = append(t.lines, time.Now().Format("15:04:05")+" "+req+" -> "+result)
	if len(t.lines) > maxTraceLines {
		t.lines = t.lines[1:]
	}
}

func safeURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "(local)"
	}
	return u.Scheme + "://" + u.Host + u.Path
}

// save writes a screenshot and the request log to a private temp folder.
// It returns the shared path of the two files without extension, or "" if
// the folder cannot be created.
func (t *publishTrace) save(page *rod.Page) string {
	dir := filepath.Join(os.TempDir(), "rednote-debug")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		slog.Warn("无法创建调试目录", "error", err)
		return ""
	}
	base := filepath.Join(dir, time.Now().Format("20060102-150405"))

	t.mu.Lock()
	var log []byte
	for _, line := range t.lines {
		log = append(log, line+"\n"...)
	}
	t.mu.Unlock()
	if err := os.WriteFile(base+".log", log, 0o600); err != nil {
		slog.Warn("无法保存请求记录", "error", err)
	}

	shot, err := page.Timeout(20*time.Second).Screenshot(false, nil)
	if err == nil {
		err = os.WriteFile(base+".png", shot, 0o600)
	}
	if err != nil {
		slog.Warn("无法保存截图", "error", err)
	}
	slog.Info("操作失败，调试信息已保存", "path", base)
	return base
}

// withDebugFiles runs a browser action and, if it fails or panics, saves a
// screenshot and request log and names them in the error.
func withDebugFiles(page *rod.Page, action func() error) error {
	trace := startPublishTrace(page)
	defer trace.stop()

	var err error
	if panicked := rod.Try(func() { err = action() }); panicked != nil {
		err = panicked
	}
	if err != nil {
		if base := trace.save(page); base != "" {
			err = fmt.Errorf("%w（调试文件 debug files: %s.png / .log）", err, base)
		}
	}
	return err
}

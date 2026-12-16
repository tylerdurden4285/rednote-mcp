package main

import (
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

const defaultIdleTimeout = 30 * time.Minute

// idleTimeoutFromEnv reads XHS_IDLE_MINUTES. 0 turns the idle shutdown off;
// an empty or invalid value falls back to the default.
func idleTimeoutFromEnv() time.Duration {
	minutes, err := strconv.Atoi(strings.TrimSpace(os.Getenv("XHS_IDLE_MINUTES")))
	if err != nil || minutes < 0 {
		return defaultIdleTimeout
	}
	return time.Duration(minutes) * time.Minute
}

// idleTracker measures how long the server has gone without work. A request
// that is still running counts as work, so a long publish is never cut off.
type idleTracker struct {
	mu     sync.Mutex
	active int
	last   time.Time
}

func newIdleTracker(now time.Time) *idleTracker {
	return &idleTracker{last: now}
}

func (t *idleTracker) begin() {
	t.mu.Lock()
	t.active++
	t.mu.Unlock()
}

func (t *idleTracker) end(now time.Time) {
	t.mu.Lock()
	t.active--
	t.last = now
	t.mu.Unlock()
}

func (t *idleTracker) idleFor(now time.Time) time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.active > 0 {
		return 0
	}
	return now.Sub(t.last)
}

// idleTracked reports whether a request counts as work. Health checks and the
// MCP client's open GET stream would otherwise keep the server alive forever.
func idleTracked(method, path string) bool {
	if path == "/health" {
		return false
	}
	return !(method == "GET" && strings.HasPrefix(path, "/mcp"))
}

func idleMiddleware(t *idleTracker) gin.HandlerFunc {
	return func(c *gin.Context) {
		if t == nil || !idleTracked(c.Request.Method, c.Request.URL.Path) {
			c.Next()
			return
		}
		t.begin()
		defer func() { t.end(time.Now()) }()
		c.Next()
	}
}

// watchIdle calls stop once the server has been idle for timeout.
func watchIdle(t *idleTracker, timeout time.Duration, stop func()) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		if idle := t.idleFor(time.Now()); idle >= timeout {
			logrus.Infof("no requests for %s; stopping (XHS_IDLE_MINUTES sets the limit, 0 turns it off)", idle.Round(time.Minute))
			stop()
			return
		}
	}
}

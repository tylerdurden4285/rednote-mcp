package main

import (
	"testing"
	"time"
)

func TestIdleTrackerCountsOnlyQuietTime(t *testing.T) {
	start := time.Unix(1000, 0)
	tr := newIdleTracker(start)

	if got := tr.idleFor(start.Add(10 * time.Minute)); got != 10*time.Minute {
		t.Fatalf("idle with no requests = %v, want 10m", got)
	}

	tr.begin()
	if got := tr.idleFor(start.Add(2 * time.Hour)); got != 0 {
		t.Fatalf("idle during a running request = %v, want 0", got)
	}

	tr.end(start.Add(2 * time.Hour))
	if got := tr.idleFor(start.Add(2*time.Hour + 5*time.Minute)); got != 5*time.Minute {
		t.Fatalf("idle after a request finished = %v, want 5m", got)
	}
}

func TestIdleTimeoutFromEnv(t *testing.T) {
	cases := map[string]time.Duration{
		"":     30 * time.Minute,
		"45":   45 * time.Minute,
		"0":    0,
		"-3":   30 * time.Minute,
		"soon": 30 * time.Minute,
	}
	for value, want := range cases {
		t.Setenv("XHS_IDLE_MINUTES", value)
		if got := idleTimeoutFromEnv(); got != want {
			t.Errorf("XHS_IDLE_MINUTES=%q gives %v, want %v", value, got, want)
		}
	}
}

func TestIdleTrackedSkipsHealthAndMCPStream(t *testing.T) {
	cases := []struct {
		method, path string
		want         bool
	}{
		{"GET", "/health", false},
		{"GET", "/mcp", false},
		{"POST", "/mcp", true},
		{"GET", "/api/v1/notes", true},
		{"POST", "/api/v1/publish", true},
	}
	for _, c := range cases {
		if got := idleTracked(c.method, c.path); got != c.want {
			t.Errorf("idleTracked(%s %s) = %v, want %v", c.method, c.path, got, c.want)
		}
	}
}

func TestSystemdListenerOnlyWhenHandedASocket(t *testing.T) {
	t.Setenv("LISTEN_PID", "")
	t.Setenv("LISTEN_FDS", "")
	if l, err := systemdListener(); l != nil || err != nil {
		t.Fatalf("no socket handed over: got listener %v, err %v", l, err)
	}

	// A socket meant for another process must be ignored.
	t.Setenv("LISTEN_PID", "1")
	t.Setenv("LISTEN_FDS", "1")
	if l, err := systemdListener(); l != nil || err != nil {
		t.Fatalf("socket for another process: got listener %v, err %v", l, err)
	}
}

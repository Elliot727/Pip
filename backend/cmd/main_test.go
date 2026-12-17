package main

import (
	"net/http"
	"testing"
	"time"
)

func TestNewHTTPServerTimeouts(t *testing.T) {
	s := newHTTPServer(":0", http.NotFoundHandler())
	if s.ReadHeaderTimeout != 10*time.Second {
		t.Fatalf("ReadHeaderTimeout %v, want 10s", s.ReadHeaderTimeout)
	}
	if s.ReadTimeout == 0 || s.WriteTimeout == 0 || s.IdleTimeout == 0 {
		t.Fatalf("timeouts not set: read=%v write=%v idle=%v", s.ReadTimeout, s.WriteTimeout, s.IdleTimeout)
	}
}

func TestListenAddrDefault(t *testing.T) {
	t.Setenv("PIP_BIND", "")
	t.Setenv("PORT", "")
	if got := listenAddr(); got != "127.0.0.1:8080" {
		t.Fatalf("addr %q, want 127.0.0.1:8080", got)
	}
}

func TestListenAddrBindEnv(t *testing.T) {
	t.Setenv("PIP_BIND", "0.0.0.0")
	t.Setenv("PORT", "")
	if got := listenAddr(); got != "0.0.0.0:8080" {
		t.Fatalf("addr %q, want 0.0.0.0:8080", got)
	}
}

func TestListenAddrPort(t *testing.T) {
	t.Setenv("PIP_BIND", "")
	t.Setenv("PORT", "9090")
	if got := listenAddr(); got != "127.0.0.1:9090" {
		t.Fatalf("addr %q, want 127.0.0.1:9090", got)
	}
}

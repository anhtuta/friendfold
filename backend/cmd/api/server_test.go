package main

import (
	"net/http"
	"testing"
)

func TestNewServerBoundsEveryPhase(t *testing.T) {
	t.Parallel()
	srv := newServer(":0", http.NotFoundHandler())
	if srv.ReadHeaderTimeout <= 0 || srv.ReadTimeout <= 0 || srv.WriteTimeout <= 0 || srv.IdleTimeout <= 0 {
		t.Fatalf("a timeout is unset: header %v, read %v, write %v, idle %v",
			srv.ReadHeaderTimeout, srv.ReadTimeout, srv.WriteTimeout, srv.IdleTimeout)
	}
	if srv.WriteTimeout <= srv.ReadTimeout {
		t.Fatalf("write timeout %v leaves no time to respond after a %v read", srv.WriteTimeout, srv.ReadTimeout)
	}
}

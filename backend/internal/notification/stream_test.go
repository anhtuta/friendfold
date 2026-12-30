package notification

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const patience = 5 * time.Second

// serve starts a server that ends normal requests after 100 ms.
func (f *fixture) serve(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewUnstartedServer(f.h)
	srv.Config.ReadTimeout = 100 * time.Millisecond
	srv.Config.WriteTimeout = 100 * time.Millisecond
	srv.Config.RegisterOnShutdown(f.hub.Close)
	srv.Start()
	t.Cleanup(srv.Close)
	return srv
}

// open starts a stream. Its lines arrive on the channel, which is closed when
// the stream ends.
func open(t *testing.T, srv *httptest.Server, c *http.Cookie) <-chan string {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/notifications/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(c)
	res, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })
	if res.StatusCode != http.StatusOK || res.Header.Get("Content-Type") != "text/event-stream" || res.Header.Get("Cache-Control") != "no-store" {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("stream = %d %v %s", res.StatusCode, res.Header, body)
	}
	lines := make(chan string, 1000)
	go func() {
		defer close(lines)
		for s := bufio.NewScanner(res.Body); s.Scan(); {
			lines <- s.Text()
		}
	}()
	return lines
}

// waitLine skips lines until want. An empty want waits for the end.
func waitLine(t *testing.T, lines <-chan string, want string) {
	t.Helper()
	timeout := time.After(patience)
	for {
		select {
		case line, ok := <-lines:
			if !ok && want == "" || ok && want != "" && line == want {
				return
			}
			if !ok {
				t.Fatalf("stream ended before %q", want)
			}
		case <-timeout:
			t.Fatalf("no %q", want)
		}
	}
}

func TestStream(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.handler.heartbeatEvery = 50 * time.Millisecond
	srv := f.serve(t)
	c := f.cookie(t, minh)
	lines, others := open(t, srv, c), open(t, srv, f.cookie(t, lan))
	for _, want := range []string{"event: unread", `data: {"unreadCount":2}`, ""} {
		if got := <-lines; got != want {
			t.Fatalf("line = %q, want %q", got, want)
		}
	}
	// Far past the server's timeouts.
	for range 10 {
		waitLine(t, lines, ": keep-alive")
	}
	// Marking as read in another tab.
	if rec := f.do(readOne, webOrigin, c); rec.Code != http.StatusOK {
		t.Fatal(rec.Code)
	}
	waitLine(t, lines, `data: {"unreadCount":1}`)
	if rec := f.do(readAll, webOrigin, c); rec.Code != http.StatusOK {
		t.Fatal(rec.Code)
	}
	waitLine(t, lines, `data: {"unreadCount":0}`)

	// Someone else's stream only had its first event.
	f.hub.Close()
	events := 0
	for line := range others {
		if strings.HasPrefix(line, "data:") {
			events++
		}
	}
	if events != 1 {
		t.Errorf("another user got %d events, want 1", events)
	}
}

func TestStreamEndsWithTheSession(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]func(*fixture, *http.Cookie) error{
		"logout": func(f *fixture, c *http.Cookie) error { return f.sess.Delete(context.Background(), c.Value) },
		"password change": func(f *fixture, _ *http.Cookie) error {
			_, err := f.sess.BumpGeneration(context.Background(), minh)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			f.handler.heartbeatEvery = 20 * time.Millisecond
			f.handler.sessionCheckEvery = 50 * time.Millisecond
			c := f.cookie(t, minh)
			lines := open(t, f.serve(t), c)
			for range 10 { // several checks of a session that is still valid
				waitLine(t, lines, ": keep-alive")
			}
			if err := end(f, c); err != nil {
				t.Fatal(err)
			}
			waitLine(t, lines, "")
		})
	}
}

func TestShutdownEndsStreams(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	srv := f.serve(t)
	lines := open(t, srv, f.cookie(t, minh))
	waitLine(t, lines, "event: unread")
	ctx, cancel := context.WithTimeout(context.Background(), patience)
	defer cancel()
	if err := srv.Config.Shutdown(ctx); err != nil {
		t.Errorf("Shutdown = %v", err)
	}
	waitLine(t, lines, "")
}

func isTold(t *testing.T, step string, sub *subscription) {
	t.Helper()
	select {
	case <-sub.changed:
	case <-time.After(patience):
		t.Fatalf("%s: not told about a change", step)
	}
}

func TestHub(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	subscribe := func(user int64) *subscription {
		t.Helper()
		sub, err := f.hub.subscribe(ctx, user)
		if err != nil {
			t.Fatal(err)
		}
		return sub
	}
	listeners := func(user int64) int { return f.pubsub.PubSubNumSub(channel(user))[channel(user)] }

	a, b, other := subscribe(minh), subscribe(minh), subscribe(lan)
	if n := listeners(minh); n != 1 {
		t.Errorf("%d Redis subscriptions for two streams, want 1", n)
	}
	f.hub.Publish(ctx, minh, lan, minh)
	isTold(t, "first", a)
	isTold(t, "second", b)
	isTold(t, "other user", other)

	a.close()
	a.close()
	f.hub.Publish(ctx, minh)
	isTold(t, "after the other stream closed", b)

	// Messages may be missed while Redis is away, so everyone looks again.
	f.pubsub.Close()
	if err := f.pubsub.Restart(); err != nil {
		t.Fatal(err)
	}
	isTold(t, "after Redis restarted", b)

	b.close()
	for deadline := time.Now().Add(patience); listeners(minh) != 0; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("still subscribed after the last stream closed")
		}
	}
	again := subscribe(minh)
	f.hub.Publish(ctx, minh)
	isTold(t, "a new stream", again)

	var none *Hub
	none.Publish(ctx, minh)
}

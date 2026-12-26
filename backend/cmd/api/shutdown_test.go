package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/anhtuta/friendfold/backend/internal/platform/mail"
)

// slowSender reports how each send ended.
type slowSender struct {
	started chan struct{}
	takes   time.Duration
	result  chan error
}

func (s *slowSender) Send(ctx context.Context, _ mail.Message) error {
	close(s.started)
	var err error
	select {
	case <-time.After(s.takes):
	case <-ctx.Done():
		err = ctx.Err()
	}
	s.result <- err
	return err
}

// idleWorker has no event in progress.
type idleWorker struct{}

func (idleWorker) Shutdown(context.Context) error { return nil }

type failingServer struct{}

func (failingServer) Shutdown(context.Context) error { return errors.New("still draining") }

func startSend(t *testing.T, takes time.Duration) (*mail.Queue, *slowSender, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	sender := &slowSender{started: make(chan struct{}), takes: takes, result: make(chan error, 1)}
	q := mail.NewQueue(sender, slog.New(slog.NewTextHandler(io.Discard, nil)), 1, ctx)
	q.Enqueue(mail.Message{UserID: 1})
	<-sender.started
	return q, sender, cancel
}

func TestShutdownFinishesMailInProgress(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		srv     shutdowner
		wantErr bool
	}{
		"http drained":     {&http.Server{}, false},
		"http not drained": {failingServer{}, true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			q, sender, cancel := startSend(t, 100*time.Millisecond)
			ctx, done := context.WithTimeout(context.Background(), 5*time.Second)
			defer done()
			if err := shutdown(ctx, tc.srv, idleWorker{}, q, cancel); (err != nil) != tc.wantErr {
				t.Errorf("shutdown err = %v, wantErr %v", err, tc.wantErr)
			}
			if err := <-sender.result; err != nil {
				t.Errorf("send was aborted: %v", err)
			}
		})
	}
}

func TestShutdownCancelsMailAfterDeadline(t *testing.T) {
	t.Parallel()
	q, sender, cancel := startSend(t, time.Minute)
	ctx, done := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer done()
	if err := shutdown(ctx, &http.Server{}, idleWorker{}, q, cancel); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("shutdown err = %v, want deadline exceeded", err)
	}
	select {
	case err := <-sender.result:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("send err = %v, want canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Error("hung send was not cancelled")
	}
}

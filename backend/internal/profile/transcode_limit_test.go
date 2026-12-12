package profile

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	httpx "github.com/anhtuta/friendfold/backend/internal/platform/http"
	"github.com/anhtuta/friendfold/backend/internal/platform/session"
)

func TestTranscodeRunsAFewAtATime(t *testing.T) {
	t.Parallel()
	svc, _ := testMediaService(t)
	var running, peak atomic.Int32
	svc.transcode = func([]byte, int) (transcoded, error) {
		n := running.Add(1)
		defer running.Add(-1)
		for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
		}
		time.Sleep(10 * time.Millisecond)
		return transcoded{}, nil
	}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.transcodeBounded(context.Background(), nil, 1); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if got := peak.Load(); got != maxTranscodes {
		t.Fatalf("%d images processed at once, want %d", got, maxTranscodes)
	}
}

func TestUploadBusyWhenNoSlotFrees(t *testing.T) {
	t.Parallel()
	svc, store := testMediaService(t)
	svc.transcodeWait = 10 * time.Millisecond
	fillTranscodeSlots(svc)
	_, err := svc.UploadImage(context.Background(), 1, "203.0.113.9", KindAvatar, encodeJPEG(t, 8, 8))
	if !errors.Is(err, ErrMediaBusy) {
		t.Fatalf("err = %v, want ErrMediaBusy", err)
	}
	if len(store.data) != 0 {
		t.Fatal("busy upload stored an object")
	}
}

func TestTranscodeCancelledWhileWaiting(t *testing.T) {
	t.Parallel()
	svc, _ := testMediaService(t)
	svc.transcodeWait = time.Minute
	fillTranscodeSlots(svc)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := svc.transcodeBounded(ctx, encodeJPEG(t, 8, 8), 8)
		done <- err
	}()
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("cancelled upload kept waiting")
	}

	// The cancelled upload must not hold a slot: all of them can be used again.
	for i := 0; i < maxTranscodes; i++ {
		<-svc.transcodeSem
	}
	if _, err := svc.transcodeBounded(context.Background(), encodeJPEG(t, 8, 8), 8); err != nil {
		t.Fatal(err)
	}
}

func TestTranscodeReleasesSlot(t *testing.T) {
	t.Parallel()
	svc, _ := testMediaService(t)
	svc.transcodeWait = 10 * time.Millisecond
	for i := 0; i < maxTranscodes+1; i++ {
		if _, err := svc.transcodeBounded(context.Background(), []byte("not an image"), 8); !errors.Is(err, ErrInvalidImage) {
			t.Fatalf("bad image %d: %v", i, err)
		}
		if _, err := svc.transcodeBounded(context.Background(), encodeJPEG(t, 8, 8), 8); err != nil {
			t.Fatalf("good image %d: %v", i, err)
		}
	}
	if n := len(svc.transcodeSem); n != 0 {
		t.Fatalf("%d slots still held", n)
	}
}

func TestHandlerUploadBusy(t *testing.T) {
	t.Parallel()
	svc, _ := testMediaService(t)
	svc.transcodeWait = 10 * time.Millisecond
	fillTranscodeSlots(svc)
	sess := session.NewStore(svc.cache.rdb)
	sid, err := sess.Create(context.Background(), session.Record{UserID: 1})
	if err != nil {
		t.Fatal(err)
	}
	r := chi.NewRouter()
	NewHandler(svc, sess, "http://localhost:3000").Mount(r)
	rec := doMultipart(t, r, "/v1/me/profile/avatar", "a.jpg", encodeJPEG(t, 8, 8),
		[]*http.Cookie{{Name: httpx.SessionCookieName, Value: sid}})
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), `"media_busy"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func fillTranscodeSlots(svc *Service) {
	for i := 0; i < maxTranscodes; i++ {
		svc.transcodeSem <- struct{}{}
	}
}

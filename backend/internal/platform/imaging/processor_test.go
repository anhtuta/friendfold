package imaging

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestTranscodeSeveralSizesFromOneDecode(t *testing.T) {
	t.Parallel()
	outs, err := Transcode(encodeJPEG(t, 3000, 1500), 1080, 2048, 4000)
	if err != nil {
		t.Fatal(err)
	}
	want := [][2]int{{1080, 540}, {2048, 1024}, {3000, 1500}}
	for i, o := range outs {
		if o.Width != want[i][0] || o.Height != want[i][1] {
			t.Errorf("output %d = %dx%d, want %dx%d", i, o.Width, o.Height, want[i][0], want[i][1])
		}
		if dec := decodeJPEG(t, o.JPEG); dec.Bounds().Dx() != o.Width {
			t.Errorf("output %d decodes to width %d", i, dec.Bounds().Dx())
		}
	}
	if _, err := Transcode(encodeJPEG(t, 8, 8)); err == nil {
		t.Fatal("no output size accepted")
	}
}

func TestProcessorRunsAFewAtATime(t *testing.T) {
	t.Parallel()
	p := NewProcessor(DefaultSlots, time.Minute)
	var running, peak atomic.Int32
	p.transcode = func([]byte, ...int) ([]Output, error) {
		n := running.Add(1)
		defer running.Add(-1)
		for old := peak.Load(); n > old && !peak.CompareAndSwap(old, n); old = peak.Load() {
		}
		time.Sleep(10 * time.Millisecond)
		return nil, nil
	}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := p.Process(context.Background(), nil, 1); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if got := peak.Load(); got != DefaultSlots {
		t.Fatalf("%d images processed at once, want %d", got, DefaultSlots)
	}
}

func fill(t *testing.T, p *Processor) []func() {
	t.Helper()
	var releases []func()
	for i := 0; i < cap(p.sem); i++ {
		release, err := p.Acquire(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		releases = append(releases, release)
	}
	return releases
}

func TestProcessorBusyWhenNoSlotFrees(t *testing.T) {
	t.Parallel()
	p := NewProcessor(2, 10*time.Millisecond)
	fill(t, p)
	if _, err := p.Process(context.Background(), encodeJPEG(t, 8, 8), 8); !errors.Is(err, ErrBusy) {
		t.Fatalf("err = %v, want ErrBusy", err)
	}
}

func TestProcessorCancelledWhileWaiting(t *testing.T) {
	t.Parallel()
	p := NewProcessor(2, time.Minute)
	releases := fill(t, p)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := p.Process(ctx, encodeJPEG(t, 8, 8), 8)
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
	// The cancelled call must not hold a slot.
	for _, release := range releases {
		release()
	}
	if _, err := p.Process(context.Background(), encodeJPEG(t, 8, 8), 8); err != nil {
		t.Fatal(err)
	}
}

func TestProcessorReleasesSlot(t *testing.T) {
	t.Parallel()
	p := NewProcessor(2, 10*time.Millisecond)
	for i := 0; i < 3; i++ {
		if _, err := p.Process(context.Background(), []byte("not an image"), 8); !errors.Is(err, ErrInvalidImage) {
			t.Fatalf("bad image %d: %v", i, err)
		}
		if _, err := p.Process(context.Background(), encodeJPEG(t, 8, 8), 8); err != nil {
			t.Fatalf("good image %d: %v", i, err)
		}
	}
	if n := len(p.sem); n != 0 {
		t.Fatalf("%d slots still held", n)
	}
}

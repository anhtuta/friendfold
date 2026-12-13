package imaging

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	// DefaultSlots is how many images one API process decodes at once.
	DefaultSlots = 2
	// DefaultWait is how long an upload waits for a slot before ErrBusy.
	DefaultWait = 10 * time.Second
)

// ErrBusy means no processing slot became free in time. Nothing was done.
var ErrBusy = errors.New("imaging: busy")

// Processor limits how many images are decoded at once. Create one per
// process and share it, so every upload path counts against the same limit.
type Processor struct {
	sem       chan struct{}
	wait      time.Duration
	transcode func(raw []byte, maxLongs ...int) ([]Output, error)
}

// NewProcessor allows slots images at once; a caller waits at most wait.
func NewProcessor(slots int, wait time.Duration) *Processor {
	if slots < 1 {
		slots = 1
	}
	return &Processor{sem: make(chan struct{}, slots), wait: wait, transcode: Transcode}
}

// Acquire waits for a slot. It returns ErrBusy when none frees up within the
// wait, and stops waiting if ctx ends. Call release exactly once.
func (p *Processor) Acquire(ctx context.Context) (release func(), err error) {
	timer := time.NewTimer(p.wait)
	defer timer.Stop()
	select {
	case p.sem <- struct{}{}:
		return func() { <-p.sem }, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("imaging wait: %w", ctx.Err())
	case <-timer.C:
		return nil, ErrBusy
	}
}

// Process runs Transcode in a slot.
func (p *Processor) Process(ctx context.Context, raw []byte, maxLongs ...int) ([]Output, error) {
	release, err := p.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	return p.transcode(raw, maxLongs...)
}

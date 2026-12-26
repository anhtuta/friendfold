package main

import (
	"context"
	"errors"
	"fmt"
)

type shutdowner interface {
	Shutdown(ctx context.Context) error
}

// shutdown drains HTTP requests, then the event being handled and the mail the
// requests queued, within ctx. Events that are left wait for the next start.
func shutdown(ctx context.Context, srv, events, mailer shutdowner, cancelMail context.CancelFunc) error {
	var errs []error
	if err := srv.Shutdown(ctx); err != nil {
		errs = append(errs, fmt.Errorf("http shutdown: %w", err))
	}
	if err := events.Shutdown(ctx); err != nil {
		errs = append(errs, fmt.Errorf("events shutdown: %w", err))
	}
	// Wait before cancelling: cancelMail aborts sends that are in progress.
	if err := mailer.Shutdown(ctx); err != nil {
		errs = append(errs, fmt.Errorf("mail shutdown: %w", err))
	}
	cancelMail()
	return errors.Join(errs...)
}

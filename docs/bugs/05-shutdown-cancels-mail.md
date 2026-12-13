# BUG-05: Shutdown cancels emails that are being sent

**Status:** Fixed  
**Severity:** Medium  
**Module:** platform  
**Reproduced:** Yes, by its regression tests

## Problem

On every deploy or restart, verification and reset emails in progress can be lost. The user was told to check their inbox and nothing arrives.

The accounts plan says the API "waits for in-flight sends on SIGINT/SIGTERM".

## Cause

`run` in [`main.go`](../../backend/cmd/api/main.go) calls `mailCancel()` before `mailer.Shutdown(...)`. Cancelling that context aborts the sends that `Shutdown` is supposed to wait for.

## How to reproduce

Use a slow sender, enqueue a message, then shut down.

## Proposed fix

- Call `mailer.Shutdown` first, and cancel the context only after it finishes or runs out of time.
- Do the same on the path where the HTTP shutdown fails.
- Check the time budget: HTTP and mail share 10 seconds, and a single send may take 10 seconds.

## Acceptance criteria

- [x] A send in progress at shutdown completes if it fits in the budget.
- [x] Shutdown still ends on time when a send hangs.

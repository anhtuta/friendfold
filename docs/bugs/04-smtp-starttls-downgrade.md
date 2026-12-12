# BUG-04: Email can be sent unencrypted when STARTTLS is required

**Status:** Open  
**Severity:** High  
**Module:** platform  
**Reproduced:** No (found by code review)

## Problem

An operator sets `SMTP_STARTTLS=true` and expects encrypted delivery. If the mail server does not offer STARTTLS, mail is still sent in plaintext with no warning when no SMTP username is configured. Those emails contain password reset and verification links.

## Cause

`Send` in [`mail/smtp.go`](../../backend/internal/platform/mail/smtp.go) starts TLS only if the server advertises it, and otherwise carries on. When a username is configured, Go's `PlainAuth` refuses to send credentials over an unencrypted remote connection, so that case fails instead of leaking.

## How to reproduce

Not confirmed yet. Point the sender at a fake SMTP server that does not advertise STARTTLS, with `StartTLS: true` and no username.

## Proposed fix

- Return an error before sending anything if STARTTLS is required and the server does not offer it.
- Keep `SMTP_STARTTLS=false` working for local Mailpit.

## Acceptance criteria

- [ ] With STARTTLS required and not offered, `Send` fails and no message data is transmitted.
- [ ] Sending to Mailpit with STARTTLS off still works.

# Commits and style

## Commit messages

```
type(scope) id: imperative summary
```

This is Conventional Commits with an ID added. The ID says what the commit is for: `f-NN` for a feature plan, `bug-NN` for a bug, or `td-NN` for tech debt, in lowercase and with the number from its doc. Leave it out only when none applies, such as a change to these rules: `docs: summary`.

Types: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`.

Scopes: `auth`, `profile`, `friend`, `post`, `feed`, `reaction`, `comment`, `notification`, `safety`, `platform`, `web`, `docs`, `ci`.

Examples: `feat(auth) f-02: verify email with one-time token`, `fix(friend) bug-02: stop a block and an accept from racing`, `fix(platform) td-02: load friends in one query`.

Do not put multiple unrelated types in one commit. PR titles use the same format, with the type and ID of the main commit.

**Git LFS:** binary files (images, video, fonts, and other non-text assets) must go through Git LFS (see `.gitattributes`). Do not commit them as regular git blobs.

## Go

- `gofmt` / `goimports`; `golangci-lint` once it is in CI.
- `context.Context` is the first parameter. Honor cancelation.
- Wrap errors with `fmt.Errorf("verb: %w", err)`. Return sentinel errors (`ErrNotFound`, `ErrForbidden`) from services; map them to HTTP in the handler.
- Package names are short and singular (`friend`, not `friends`).
- No `init()` that dials the network. Constructors take dependencies explicitly.
- Structured logs only (`slog` or equivalent) with `request_id` and `user_id` fields. Never `fmt.Println` in module code.

## TypeScript / React

- `strict: true`. No `any`. No non-null assertions except at a documented boundary (generated OpenAPI types).
- Next.js App Router. Server Components by default. `"use client"` only for interactivity (forms, infinite scroll, websockets).
- Named exports. File name matches the exported component or function.
- Colocate a component with its tests and styles. Shared UI lives under `frontend/` in a `components/` tree once foundation exists — do not invent a second design system.

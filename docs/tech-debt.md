# Tech debt

Weak patterns and missing infrastructure that are not bugs by themselves. Defects go in [bugs/](bugs/README.md). An item that needs real design becomes a feature plan or an ADR.

**Status** is `Open` or `Done`, updated in the same PR as the change. One item per PR. No PR links.

| ID | Problem | Suggested change | Status |
| --- | --- | --- | --- |
| TD-01 | No automated test runs the stores or migrations against Postgres. Services are tested with in-memory fakes whose transactions do not roll back, and the `sqlc` package tests only search migration files for text. | Run Postgres in the backend CI job, apply the migrations up and down, and test each store against it. | Done |
| TD-02 | Friend lists load people one at a time: `ByIDs` in [people.go](../backend/cmd/api/people.go) runs two queries per person, about 100 for a page of 50. The [friends plan](features/04-friends.md) says "Do not N+1". | Add batch lookups to the profile and auth stores, making two queries per page. | Done |
| TD-03 | `requireSession` exists in three handlers. The profile and friend copies report a Redis outage as "not logged in" (401); auth returns 500. | Share one middleware in `internal/platform` that returns 401 only when the session is missing. | Done |
| TD-04 | The HTTP server limits only the time to read headers ([main.go](../backend/cmd/api/main.go)), so slow request bodies can hold connections open. | Add body read, write and idle timeouts, with enough room for image uploads. | Done |
| TD-05 | Missing settings silently fall back to local values ([config.go](../backend/internal/platform/config/config.go)), including the database URL and S3 keys. Every replica defaults to Snowflake worker ID 1, which can produce duplicate IDs. | Require these values unless `APP_ENV=development`. Unset means production, so a forgotten setting stops startup. | Done |
| TD-06 | The read database pool is opened but never queried, yet readiness fails if it is down. | Leave it out of the readiness check until a query uses it. The pool and `DATABASE_READ_URL` stay. | Done |
| TD-07 | CI has no dependency scan (the [overview](00-project-overview.md) calls for one) and does not check that `schema.d.ts` matches the OpenAPI spec. `go.mod` says Go 1.22 while CI uses 1.24. | Use Go 1.27 everywhere. Fail CI on any Go vulnerability that affects our code, on high or critical web ones, and when `schema.d.ts` is out of date. | Done |
| TD-08 | Signup requires agreeing to the Privacy Policy and Terms, but neither page exists. | Publish both pages and link them from signup. The text must come from the owner; needed before launch. | Open |
| TD-09 | The multipart upload reader is copied in the profile and post handlers ([profile handler.go](../backend/internal/profile/handler.go), post `upload.go`). The profile copy also leaves multipart temp files for the server to clean up. | Move one reader to `internal/platform/http`, returning shared "too large" and "invalid" errors, and remove the form's temp files after reading. | Done |
| TD-10 | Following a link inside the app does not move keyboard focus into the new page. It stays on the header link, or on the account button after choosing from [AccountMenu.tsx](../frontend/components/AccountMenu.tsx), so keyboard and screen reader users must move through the rest of the header to reach the content. | Handle it once for the whole app: when the path changes, but not on first load, focus the new page's `<main>` or heading. Leave focus alone if the page has already placed it, such as in a form field. | Open |

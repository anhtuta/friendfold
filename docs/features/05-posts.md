# Feature 05: Posts

**Status:** Done  
**Owner:** —  
**Plan version:** 2

> The owner confirmed all nine decisions below, the details they led to, and [ADR 0011](../decisions/0011-post-photo-access.md) on 2026-12-13. Implement phases in order.

## Goal

A user can publish a text or photo post, choose who can see it (`public`, `friends`, `onlyMe`), edit its text and privacy, and delete it. Other people see the post on the author's profile and at its own link when they are allowed to.

## Scope

### In scope

- Create a post with text, 1–10 photos, or both, and a privacy setting.
- Edit the text and privacy.
- Delete a post (owner only).
- View one post at `/p/{id}`.
- List an author's posts on their profile, newest first, with cursor pagination.
- Upload photos before posting, and remove one from a draft.

### Out of scope

- Changing the photos of an existing post, link previews, and a permalink cache (Q9).
- Video, animated images, albums, tagged people, location, feelings, shares, hashtags.
- The home news feed ([06](06-news-feed.md)).
- Likes and comments. [07](07-likes-and-comments.md) adds its own count columns.
- A cleanup job for leftover photo files (Q4).
- Reports and staff removal ([09](09-safety-basics.md)).

## User stories

- As a **user**, I want to write a post and pick who sees it, so that it reaches the right people.
- As a **user**, I want to attach photos, so that I can share a moment.
- As a **user**, I want to fix a typo, change who can see a post, or delete it.
- As a **visitor**, I want to see public posts on a profile. As a **friend**, I also want to see friends-only posts.

## Functional requirements

| ID | Requirement |
| --- | --- |
| F-05-01 | The body is plain text, 0–5000 Unicode code points after trimming. Line breaks and tabs are allowed; other control characters are rejected. CRLF is stored as LF. A post needs a body, at least one photo, or both. |
| F-05-02 | Privacy is `public`, `friends` or `onlyMe`. It defaults to `friends`. |
| F-05-03 | A post has at most 10 photos, each at most 10 MiB, in JPEG, PNG or WebP. Photos go through the same processing as profile images (pixel limits, upright rotation, white background, re-encoding to JPEG without EXIF). |
| F-05-04 | `GET /v1/posts/{id}` returns 404 if the post is missing, deleted, or not visible to the viewer. All three responses are identical. |
| F-05-05 | `GET /v1/users/{username}/posts` returns only posts the viewer can see, newest first. An unknown user or a blocked pair gets 404. |
| F-05-06 | The owner can edit the body, the privacy, or both. `edited_at` is set only when the stored body changes (Q6). An edit cannot leave a post with no text and no photos. |
| F-05-07 | The owner can delete a post. It returns 404 from then on, and its photo files are deleted (Q3). |
| F-05-08 | A signed-in user sees the composer on `/` and on their own profile. After posting from `/`, the new post appears at the top of the feed ([06](06-news-feed.md)). |
| F-05-09 | Creating a post and changing its privacy each call the `Events` interface, which does nothing. An event failure is logged and does not fail the request. Deleting a post saves an outbox event in the same transaction ([ADR 0014](../decisions/0014-transactional-outbox.md)), which removes its notifications ([08](08-notifications.md)). |
| F-05-10 | Photos are uploaded first, then attached by ID when the post is created (Q2). Only the uploader can attach a photo, only once, and only within 24 hours of uploading it. |
| F-05-11 | A user can have at most 20 unattached photos uploaded in the last 24 hours (Q4). Older ones stop counting, so abandoned uploads cannot lock anyone out. |
| F-05-12 | Posting requires a username, because the author link and profile timeline depend on it. It does not require a verified email (Q8). |

## Data model

The `post` module owns these tables. IDs are Snowflake `BIGINT` ([ADR 0006](../decisions/0006-snowflake-ids.md)).

### `posts`

| Column | Type | Notes |
| --- | --- | --- |
| `id` | `BIGINT PK` | |
| `author_id` | `BIGINT NOT NULL` | Shard key. `REFERENCES users(id) ON DELETE CASCADE` until we shard |
| `body` | `TEXT NOT NULL DEFAULT ''` | `CHECK (char_length(body) <= 5000)` |
| `privacy` | `TEXT NOT NULL` | `CHECK` in `public`, `friends`, `only_me`. JSON uses `onlyMe` |
| `created_at` | `timestamptz NOT NULL` | |
| `updated_at` | `timestamptz NOT NULL` | Any change |
| `edited_at` | `timestamptz NULL` | Body changes only |
| `deleted_at` | `timestamptz NULL` | |

Indexes:

- PK `(id)`
- `posts_feed_idx` on `(author_id, created_at DESC, id DESC) INCLUDE (privacy) WHERE deleted_at IS NULL`. [06](06-news-feed.md) replaced `posts_author_created_idx` with it.

### `post_media`

A row is created at upload, before the post exists.

| Column | Type | Notes |
| --- | --- | --- |
| `id` | `BIGINT PK` | The `mediaId` in the API |
| `author_id` | `BIGINT NOT NULL` | Uploader and shard key. `REFERENCES users(id) ON DELETE CASCADE` |
| `post_id` | `BIGINT NULL` | NULL until attached. `REFERENCES posts(id) ON DELETE CASCADE` |
| `sort_order` | `INT NULL` | 0–9, in `mediaIds` order. NULL until attached |
| `feed_key` | `TEXT NOT NULL` | `post/{token}/feed.jpg` |
| `feed_width`, `feed_height` | `INT NOT NULL` | |
| `full_key` | `TEXT NOT NULL` | `post/{token}/full.jpg` |
| `full_width`, `full_height` | `INT NOT NULL` | |
| `bytes` | `INT NOT NULL` | Both files together |
| `created_at` | `timestamptz NOT NULL` | |

Every stored file is `image/jpeg`, so there is no MIME column. URLs are built from the keys when read ([ADR 0009](../decisions/0009-object-storage.md)).

Constraints and indexes:

- `CHECK ((post_id IS NULL) = (sort_order IS NULL))`, `CHECK (sort_order BETWEEN 0 AND 9)`, and positive sizes
- unique `(feed_key)` and unique `(full_key)`
- unique `post_media_post_order_key` on `(post_id, sort_order) WHERE post_id IS NOT NULL`
- `post_media_unattached_idx` on `(author_id, created_at) WHERE post_id IS NULL`

This module does not use `media_objects`, which belongs to profiles ([03](03-profiles.md)).

### Redis

Sliding windows that allow the request if Redis is down, as in 03 and 04.

| Key | Limit |
| --- | --- |
| `rate:post:create:hour:{userId}` | 10 per hour |
| `rate:post:create:day:{userId}` | 50 per day |
| `rate:post:edit:{userId}` | 60 per 15 min, edits and deletes together |
| `rate:post:media:{userId}` | 60 uploads per hour |
| `rate:post:mediadelete:{userId}` | 60 per 15 min |
| `rate:post:get:{userId}`, or `rate:post:get:ip:{ip}` when signed out | 120 per 15 min |

Invalid create requests are rejected before they count. 60 uploads per hour matches [09](09-safety-basics.md) and allows six full 10-photo posts per hour.

## Who can see a post

| Viewer | `public` | `friends` | `onlyMe` |
| --- | --- | --- | --- |
| Signed out | yes | 404 | 404 |
| Signed in, not a friend | yes | 404 | 404 |
| Friend | yes | yes | 404 |
| Author | yes | yes | yes |
| Blocked in either direction | 404 | 404 | 404 |

`CanView` applies this table to one post. The timeline finds the viewer's relationship to the author once, then filters by the allowed privacy values in SQL. That keeps pages full and avoids a check per post.

If a friendship or block check fails, the request fails with 500. It never falls back to showing the post.

Only the author can edit or delete. Anyone else gets 404, even for a post they can see.

Photo files follow [ADR 0011](../decisions/0011-post-photo-access.md): the API only gives a photo's URL to someone who can see the post, but **the URL itself works for anyone who has it**, including after the post is made more private.

## API endpoints

JSON is `camelCase` and IDs are decimal strings. Writes require a session and an `Origin` matching `WEB_ORIGIN`, and reject unknown JSON fields. The spec in `backend/api/openapi.yaml` lands first.

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| `POST` | `/v1/posts` | user | Create. 201 |
| `GET` | `/v1/posts/{id}` | optional | Get one |
| `PATCH` | `/v1/posts/{id}` | author | Edit body, privacy, or both |
| `DELETE` | `/v1/posts/{id}` | author | Delete. 204 |
| `GET` | `/v1/users/{username}/posts` | optional | Profile timeline |
| `POST` | `/v1/post-media` | user | Upload one photo, multipart `file`. 201 |
| `DELETE` | `/v1/post-media/{id}` | uploader | Remove an unattached photo. 204 |

Uploads use `/v1/post-media` because `/v1/media/{key}` already serves stored files. That endpoint also serves post photos, so its documented key pattern gains the `post/` format.

The timeline takes `limit` (default 20, max 50) and an opaque `cursor` over `(created_at, id)`, as in 04.

### Schemas

- `Post`: `id`, `author` (`id`, `username`, `displayName`, `avatarUrl`), `body`, `privacy`, `createdAt`, `editedAt` (nullable). Phase 7 adds `photos`.
- `PostPhoto`: `id`, `feed` and `full`, each with `url`, `width`, `height`. The upload response is the same shape.
- `PostList`: `items`, `nextCursor` (nullable).
- `CreatePostRequest`: `body`, `privacy`. Phase 7 adds `mediaIds` (0–10, no duplicates).
- `PatchPostRequest`: `body`, `privacy`. At least one is required.

### Errors

| Status | Code | When |
| --- | --- | --- |
| 400 | `validation_error` | Bad JSON, unknown field, empty post, body too long, bad privacy, cursor or limit |
| 400 | `invalid_media` | A `mediaId` is unknown, someone else's, already used, or older than 24 hours. The response does not say which |
| 400 | `invalid_image` | Wrong type, corrupt, or too many pixels |
| 401 | `unauthenticated` | Write without a valid session. A Redis failure is a 500, not a 401 |
| 403 | `origin_mismatch` | Write from another origin |
| 404 | `not_found` | Missing, deleted or hidden post; unknown or blocked user; not the author; photo already attached or not yours |
| 409 | `username_required` | The author has no username yet |
| 409 | `media_limit` | 20 recent unattached photos |
| 413 | `payload_too_large` | Photo over 10 MiB |
| 429 | `rate_limited` | With `Retry-After` |
| 503 | `media_busy` | No image-processing slot within 10 seconds |

## Photo upload and storage

1. **Shared image code.** Phase 6 moves processing from `internal/profile` to `internal/platform/imaging`. One instance is created in `cmd/api` and shared, so profiles and posts together process at most 2 images at once per API process.
2. **Two sizes.** Each photo is decoded once, in one slot, and saved with a long edge of at most 1080 px (`feed`) and 2048 px (`full`). Images are never enlarged.
3. **Upload.** Store both files, then insert the row. If any step fails, delete whatever was stored.
4. **Attach.** In one transaction, insert the post and claim its photos: the row must belong to the author, be unattached, and be under 24 hours old. If any photo cannot be claimed, nothing is saved.
5. **Remove from a draft.** Delete the unattached row first, then its files. A photo being attached at the same moment is either attached or removed, never both.
6. **Delete a post.** Set `deleted_at` first, then delete the files, then the `post_media` rows. If deleting a file fails, log it and keep that row so a later cleanup job can retry. The request still succeeds.

`blob.ValidateKey` must accept the two new key formats and nothing else. Never log post photo keys: request logs record `/v1/media/post/{token}/…`, and storage errors have the key replaced before they are logged.

## Module boundaries

`internal/post` does not read other modules' tables. It defines these interfaces, wired in `cmd/api` ([ADR 0004](../decisions/0004-modular-monolith.md)):

```go
type Friends interface {
    AreFriends(ctx context.Context, a, b int64) (bool, error)
    Blocked(ctx context.Context, blockerID, blockedID int64) (bool, error) // one direction; check both
}

type People interface {
    ByUsername(ctx context.Context, username string) (Person, error)
    ByIDs(ctx context.Context, ids []int64) (map[int64]Person, error)
}

type Events interface {
    PostCreated(ctx context.Context, p Post) error
    PostPrivacyChanged(ctx context.Context, p Post) error
}
```

`friend.Service` already provides both `Friends` methods. A post whose author no longer exists is treated as missing.

## Frontend pages / components

Dark theme tokens, text in `frontend/lib/copy.ts`, named exports.

| Route or component | Responsibility |
| --- | --- |
| `PostComposer` | Text, privacy, photos, submit. Disabled when empty or submitting |
| `PostCard` | Author, time, "Edited" label, text with line breaks, photos, privacy icon with an accessible name |
| `PostMenu` | Edit and delete (with confirmation), author only |
| `PostPhotos` | Photo grid, and a larger view that works by keyboard |
| `ProfilePosts` | Timeline with "Load more", empty and error states |
| `/p/[id]` | One post. Hidden and missing posts show the same not-found page |
| `/u/[username]` | Adds the composer (own profile) and `ProfilePosts` |
| `/` | Adds the composer when signed in |

- Server-side requests for posts forward the session cookie and are never cached, so one viewer's posts cannot be shown to another.
- The composer uploads photos **one at a time**, shows progress for each, and offers a retry on `media_busy`. A failed photo does not lose the text or the other photos.
- A photo's alternative text is the post's text, or "Photo by {name}" if there is none.

## Non-functional and scaling considerations

- Targets from the [overview](../00-project-overview.md): create 200 ms p95 without photos, single post and timeline 100 ms, photo processing 1 s.
- `author_id` is the shard key. `GET /v1/posts/{id}` has only a post ID, so sharding will need a way to find the author from it.
- A timeline page loads its photos in one query and its author once. Looking up many authors at once, as 06 will, takes two queries per page.
- Post photos are likely to be the first reason to move image processing to a worker. That would need a new ADR.

## Security and privacy

- Text is shown as plain text. Never use `dangerouslySetInnerHTML`.
- A privacy change applies to the next API request. There is no post cache in this feature.
- Logs may contain post ID, user ID and request ID, never post text or photo URLs.
- A deleted post's row, including its text, stays in the database. Permanent deletion belongs with account deletion ([02](02-accounts.md) phase 5), which must also delete the user's post photo files.

## Dependencies on other features

- Requires: [03](03-profiles.md) and [04](04-friends.md), both Done. The paused phases of 02 are not needed.
- Enables: 06, 07, 09.

## Implementation phases

Each phase is **one PR**, merged in this order. Text posts are usable after phase 5.

### Phase 1 — API contract for text posts

**Status:** Done  

Work:

- Add the five post endpoints, schemas and errors to `openapi.yaml`, without photos. Regenerate the frontend types.

Acceptance:

- [ ] The spec passes lint and the generated types are up to date.
- [ ] IDs are strings, and the 404 description does not reveal why a post is hidden.

### Phase 2 — `posts` migration and queries

**Status:** Done  

Work:

- Add the `posts` table, its index and its sqlc queries.

Acceptance:

- [ ] The migration runs up and down against Postgres in CI.
- [ ] Constraints reject an unknown privacy value and a body over 5000 characters.

### Phase 3 — Text post backend

**Status:** Done  

Work:

- Add `internal/post`: create, get, edit, delete, timeline, `CanView`, rate limits and no-op `Events`.

Acceptance:

- [ ] Every cell of the visibility table is tested for both the single post and the timeline.
- [ ] Only the author can edit or delete; everyone else gets 404.
- [ ] A deleted post returns 404 and leaves the timeline.
- [ ] Changing only the privacy does not set `editedAt`, and applies to the next request.
- [ ] Paging does not skip or repeat posts that share a timestamp.

### Phase 4 — Post card, permalink and profile timeline

**Status:** Done  

Work:

- Add `PostCard`, `/p/[id]` and `ProfilePosts`.

Acceptance:

- [ ] Hidden and missing posts show the same page.
- [ ] Empty, error and "Load more" states work.
- [ ] Screenshots are in the PR.

### Phase 5 — Composer, edit and delete

**Status:** Done  

Work:

- Add `PostComposer` (text only) on `/` and the user's own profile, and `PostMenu`.

Acceptance:

- [ ] Privacy starts at Friends, and an empty post cannot be submitted.
- [ ] A failed submit keeps the text.
- [ ] Delete asks for confirmation. "Edited" appears after a text change only.
- [ ] Screenshots are in the PR.

### Phase 6 — Move image processing to `platform`

**Status:** Done  

Work:

- Move decoding, rotation, resizing and the 2-slot limit to `internal/platform/imaging`, with support for several output sizes. Profiles use it. No behavior change.

Acceptance:

- [x] Existing avatar and cover tests pass, including orientation, transparency and `media_busy`.
- [x] One shared limit covers every caller.

### Phase 7 — Photo contract and migration

**Status:** Done  

Work:

- Add the `post-media` endpoints, `photos`, `mediaIds` and the new media key format to the spec.
- Add the `post_media` table and its queries.

Acceptance:

- [x] The spec passes lint and existing clients still work.
- [x] The migration runs up and down, and its constraints are tested.

### Phase 8 — Photo backend

**Status:** Done  

Work:

- Upload, remove from a draft, attach, return photos, and delete files with the post. Extend `blob.ValidateKey`.

Acceptance:

- [x] Posts with 1–10 photos keep their order. Photo-only posts work; 11 photos are rejected.
- [x] Attaching another user's, a used, or an expired photo fails and saves no post.
- [x] Two posts created at once cannot use the same photo.
- [x] A wrong file type is rejected, and stored photos contain no EXIF.
- [x] Deleting a post removes its files. A failed file deletion keeps the row and still returns 204.

### Phase 9 — Photo UI

**Status:** Done  

Work:

- Photo picker in `PostComposer`, `PostPhotos` in `PostCard`, and the larger view.

Acceptance:

- [x] Photos can be added, removed and posted in order.
- [x] One failed upload can be retried without losing the draft.
- [x] The larger view works by keyboard, and photos have alternative text.
- [x] Screenshots are in the PR.

## Testing plan

- Service: visibility table, validation limits, edit rules, photo attach rules, cleanup after failures.
- Handler: authorization, `Origin`, unknown fields, identical 404 responses, error codes.
- Postgres: constraints, timeline order and filtering, simultaneous attach and remove.
- Frontend: composer states, upload retry, delete confirmation, empty and not-found pages.
- Manual: check all three privacy settings as the author, a friend, a stranger, a blocked user and signed out.

## Decisions

The owner confirmed all nine on 2026-12-13, choosing the recommended option each time. The owner also confirmed these details: the 20-photo limit on recent unposted photos (F-05-11), the `/v1/post-media` path, requiring a username to post (F-05-12), 60 uploads per hour, and the link shown after posting from `/` (F-05-08), which the feed later replaced.

### Q1 — Who can open a photo's URL?

**Status:** Decided — option A, recorded in [ADR 0011](../decisions/0011-post-photo-access.md)

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Long random URLs (chosen)** | Simple, fast, works with a CDN | A leaked link keeps working after a privacy change |
| B. Signed URLs that expire | Leaked links stop working | Signing, private storage and harder caching |
| C. Check privacy in the API per image | Exact control | Slow, and no shared CDN cache |

### Q2 — How are photos uploaded?

**Status:** Decided — option A

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Upload photos, then create the post (chosen)** | Progress and retry per photo; small requests | Abandoned uploads need limits and cleanup |
| B. One request with everything | No abandoned uploads | Up to 100 MiB per request; one failure loses it all |

### Q3 — What happens to photos when a post is deleted?

**Status:** Decided — option A

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Delete the files, keep the post row (chosen)** | Links stop working at the source; less storage | Photos cannot be restored; cached copies may linger |
| B. Keep the files | Can be restored | Deleted photos stay reachable |

### Q4 — What about photos that are never posted?

**Status:** Decided — option A

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Limit them now, add a cleanup job later (chosen)** | Bounds abuse with little code | Some unused files stay until the job exists |
| B. Build the cleanup job now | No leftovers | Adds background-job infrastructure to this feature |

### Q5 — Which photo sizes are stored?

**Status:** Decided — option A

| Option | Pros | Cons |
| --- | --- | --- |
| **A. 1080 px and 2048 px (chosen)** | Small files in lists, detail when opened | Two files per photo |
| B. 2048 px only | Simpler | Slow lists on mobile data |

### Q6 — Does changing only the privacy show "Edited"?

**Status:** Decided — option A

| Option | Pros | Cons |
| --- | --- | --- |
| **A. No, only text changes (chosen)** | The label means the content changed; privacy changes stay private | `edited_at` does not cover every change (`updated_at` does) |
| B. Yes | One rule for all edits | Hints to others that the audience changed |

### Q7 — How many posts can a user create?

**Status:** Decided — option A

| Option | Pros | Cons |
| --- | --- | --- |
| **A. 10 per hour and 50 per day (chosen)** | Slows spam, including over a whole day | May stop a very active user |
| B. 20 per hour (the earlier value in 09) | More room | Up to 480 posts a day |

### Q8 — Can users with an unverified email post?

**Status:** Decided — option A

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Yes (chosen)** | Matches [02](02-accounts.md); easy first post | Easier for spam accounts. 09 can tighten this |
| B. No | Less spam | Blocks people whose email is late |

### Q9 — Photo editing, link previews and a permalink cache?

**Status:** Decided — option A

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Leave all three out (chosen)** | Smaller feature; privacy changes need no cache clearing | To change photos, delete and repost |
| B. Include some | More complete | Link previews fetch user-supplied addresses, and a cache can serve outdated privacy |

## Open questions

None.

# ADR 0011: Post photos use unguessable public URLs

- **Status:** Proposed
- **Date:** 2026-12-13
- **Tags:** media, privacy, posts, storage, cdn

## Context

Posts ([05](../features/05-posts.md)) have a privacy setting: `public`, `friends` or `onlyMe`. The API checks it every time it returns a post. The photos in a post are separate files, fetched by URL from `GET /v1/media/*` locally or from a CDN in production ([ADR 0009](0009-object-storage.md)).

That path has no login check and sends `Cache-Control: public, max-age=31536000, immutable`. This suits avatars and covers, which are always public. For a friends-only photo, the question is who can open its file once they have the URL.

Avatar keys contain a user ID and a Snowflake ID. Snowflake IDs are time-ordered, not secret ([ADR 0006](0006-snowflake-ids.md)), so that key format cannot protect a private photo.

## Decision

A post photo's URL works for anyone who has it, and nobody can guess it.

- The API returns photo URLs only inside a post the viewer is allowed to see, and to the uploader when they upload.
- Keys are `post/{token}/feed.jpg` and `post/{token}/full.jpg`. `token` is 16 bytes from `crypto/rand`, written as 32 lowercase hex characters. It is created by the server for each photo.
- Keys contain no user ID, post ID or time, so a shared link does not identify the author.
- The database stores keys, not URLs, as in ADR 0009.
- Object storage must not allow public listing. Full keys and URLs of post photos must not be written to application logs.
- Deleting a post deletes its photo files.

## Consequences

- Photos load straight from the CDN with no privacy check per image and no extra load on the API.
- **A person who was allowed to see a photo can share its link, and the link works for anyone.** They could also save and share the photo itself, but a link is easier to pass on.
- **Making a post more private, unfriending or blocking does not revoke photo links that someone already has.** The API stops returning the post immediately, but the files stay reachable at the same URLs.
- After a post is deleted, copies can remain in browser and CDN caches for up to a year. The production CDN setup must include purging deleted photos.
- The product must not claim that changing privacy revokes links that were already shared.
- Avatars and covers keep their current keys.

Moving to signed URLs later does not change the database, because only keys are stored. It does require making the files private at the CDN and changing how URLs are built and cached.

## Alternatives considered

- **Signed URLs that expire.** A leaked link stops working after a short time, and privacy changes take effect once existing links expire. It needs signing in the API and at the CDN, private buckets, and stable signing windows so images can still be cached. Pages left open also need fresh URLs. This is the likely next step if leaked links become a real problem.
- **Check privacy in the API for every image.** The most exact control: changes apply at once, apart from copies already in browsers. But every image request needs a session, post, friendship and block lookup, and photos cannot use a shared CDN cache. ADR 0009 also says the API must not be the long-term source of image bytes.
- **Keep Snowflake-based keys.** No new key format, but IDs are predictable enough that private photos could be found by guessing.
- **New keys whenever privacy becomes stricter.** Old links would stop working at the source. It means copying and deleting files during an edit, does not cover unfriending or blocking, and cached copies remain. Not worth the complexity for the MVP.

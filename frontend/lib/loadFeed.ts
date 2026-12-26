import type { PostList, User } from "@/lib/api/client";
import { apiBaseUrl } from "@/lib/apiBaseUrl";

export type FeedResult =
  | { kind: "ok"; viewerId: string; page: PostList }
  | { kind: "signedOut" }
  | { kind: "error" };

type Visitor = {
  sessionId: string | undefined;
  forwardedFor: string | null;
};

/**
 * Loads the first page of the visitor's feed from the Next.js server. It is
 * never cached. The result says whose feed it is, because the browser can
 * restore an old copy of Home after someone else signs in.
 *
 * Failures are a result, not an exception: Home still works without the feed.
 */
export async function loadFeed(
  visitor: Visitor,
  fetchImpl: typeof fetch = fetch,
): Promise<FeedResult> {
  if (!visitor.sessionId) {
    return { kind: "signedOut" };
  }
  const headers = new Headers({
    Accept: "application/json",
    Cookie: `friendfold_session=${visitor.sessionId}`,
  });
  if (visitor.forwardedFor) {
    headers.set("X-Forwarded-For", visitor.forwardedFor);
  }
  const get = (path: string) =>
    fetchImpl(`${apiBaseUrl()}${path}`, { headers, cache: "no-store" });
  try {
    const [me, feed] = await Promise.all([get("/v1/auth/me"), get("/v1/feed")]);
    if (me.status === 401 || feed.status === 401) {
      return { kind: "signedOut" };
    }
    if (!me.ok || !feed.ok) {
      return { kind: "error" };
    }
    const viewer = (await me.json()) as User;
    return { kind: "ok", viewerId: viewer.id, page: (await feed.json()) as PostList };
  } catch {
    return { kind: "error" };
  }
}

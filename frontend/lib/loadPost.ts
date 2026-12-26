import type { Post } from "@/lib/api/client";
import { apiBaseUrl } from "@/lib/apiBaseUrl";

export type PostResult =
  | { kind: "ok"; post: Post }
  | { kind: "notFound" }
  | { kind: "rateLimited" };

type Visitor = {
  sessionId: string | undefined;
  forwardedFor: string | null;
};

export const postIdPattern = /^[0-9]{1,20}$/;

/**
 * Loads one post from the Next.js server for a visitor. The visitor's session
 * decides what they may see, so the request is never cached. A hidden post
 * and a missing one are the same "not found".
 */
export async function loadPost(
  id: string,
  visitor: Visitor,
  fetchImpl: typeof fetch = fetch,
): Promise<PostResult> {
  if (!postIdPattern.test(id)) {
    return { kind: "notFound" };
  }
  const headers = new Headers({ Accept: "application/json" });
  if (visitor.sessionId) {
    headers.set("Cookie", `friendfold_session=${visitor.sessionId}`);
  }
  if (visitor.forwardedFor) {
    headers.set("X-Forwarded-For", visitor.forwardedFor);
  }
  const res = await fetchImpl(`${apiBaseUrl()}/v1/posts/${id}`, {
    headers,
    cache: "no-store",
  });
  if (res.status === 404) {
    return { kind: "notFound" };
  }
  if (res.status === 429) {
    return { kind: "rateLimited" };
  }
  if (!res.ok) {
    throw new Error("post lookup failed");
  }
  return { kind: "ok", post: (await res.json()) as Post };
}

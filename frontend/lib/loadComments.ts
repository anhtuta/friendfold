import type { CommentPage } from "@/lib/api/client";
import { apiBaseUrl } from "@/lib/apiBaseUrl";

import { postIdPattern } from "./loadPost";

export type CommentsResult = { kind: "ok"; page: CommentPage } | { kind: "error" };

type Visitor = {
  sessionId: string | undefined;
  forwardedFor: string | null;
};

/**
 * Loads the first page of a post's comments from the Next.js server, as the
 * visitor. It is never cached. Failures are a result, not an exception: the
 * post still shows without its comments.
 */
export async function loadComments(
  postId: string,
  visitor: Visitor,
  fetchImpl: typeof fetch = fetch,
): Promise<CommentsResult> {
  if (!postIdPattern.test(postId)) {
    return { kind: "error" };
  }
  const headers = new Headers({ Accept: "application/json" });
  if (visitor.sessionId) {
    headers.set("Cookie", `friendfold_session=${visitor.sessionId}`);
  }
  if (visitor.forwardedFor) {
    headers.set("X-Forwarded-For", visitor.forwardedFor);
  }
  try {
    const res = await fetchImpl(`${apiBaseUrl()}/v1/posts/${postId}/comments`, {
      headers,
      cache: "no-store",
    });
    if (!res.ok) {
      return { kind: "error" };
    }
    return { kind: "ok", page: (await res.json()) as CommentPage };
  } catch {
    return { kind: "error" };
  }
}

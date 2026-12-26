import type { Comment } from "@/lib/api/client";

import { makePost } from "./testPosts";

/** Lan's card; matches lanAuth. */
export const lan: Comment["author"] = {
  id: "193848201234567892",
  username: "lan",
  displayName: "Lan",
  avatarUrl: null,
};

/** Hoa, who is neither the viewer nor the post's author. */
export const hoa: Comment["author"] = {
  id: "193848201234567899",
  username: "hoa",
  displayName: "Hoa",
  avatarUrl: null,
};

/** A top-level comment by Hoa on makePost(). IDs are obviously fake. */
export function makeComment(overrides: Partial<Comment> = {}): Comment {
  const id = overrides.id ?? "1";
  return {
    id,
    postId: makePost().id,
    parentId: null,
    deleted: false,
    author: hoa,
    body: `comment ${id}`,
    createdAt: "2026-12-26T08:00:00Z",
    editedAt: null,
    replies: { items: [], nextCursor: null },
    ...overrides,
  };
}

/** A reply by Hoa. */
export function makeReply(id: string, parentId: string, overrides: Partial<Comment> = {}): Comment {
  return makeComment({ id, parentId, replies: null, ...overrides });
}

/** A comment with these replies. */
export function makeThread(
  id: string,
  replyIds: string[],
  overrides: Partial<Comment> = {},
  nextCursor: string | null = null,
): Comment {
  return makeComment({
    id,
    replies: { items: replyIds.map((r) => makeReply(r, id)), nextCursor },
    ...overrides,
  });
}

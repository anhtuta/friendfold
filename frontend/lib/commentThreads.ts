import type { Comment } from "@/lib/api/client";

/** Adds a page of comments. One that is already shown keeps its place. */
export function appendComments(items: Comment[], more: Comment[]): Comment[] {
  const shown = new Set(items.map((c) => c.id));
  return [...items, ...more.filter((c) => !shown.has(c.id))];
}

/** Puts in an edited comment. An edit comes back without its replies. */
export function replaceComment(items: Comment[], saved: Comment): Comment[] {
  return items.map((c) => {
    if (c.id === saved.id) {
      return { ...saved, replies: c.replies };
    }
    if (c.id === saved.parentId && c.replies) {
      return { ...c, replies: { ...c.replies, items: replaceComment(c.replies.items, saved) } };
    }
    return c;
  });
}

function hasReplies(c: Comment): boolean {
  return c.replies !== null && (c.replies.items.length > 0 || c.replies.nextCursor !== null);
}

/**
 * Takes out a deleted comment. With replies it becomes a placeholder, and a
 * placeholder goes away with its last reply.
 */
export function removeComment(items: Comment[], gone: Comment): Comment[] {
  return items.flatMap((c) => {
    if (c.id === gone.id) {
      return hasReplies(c)
        ? [{ ...c, deleted: true, author: null, body: null, editedAt: null }]
        : [];
    }
    if (c.id === gone.parentId && c.replies) {
      const replies = { ...c.replies, items: c.replies.items.filter((r) => r.id !== gone.id) };
      const next = { ...c, replies };
      return c.deleted && !hasReplies(next) ? [] : [next];
    }
    return [c];
  });
}

/**
 * The comment to focus after `goneId` was deleted: its placeholder, else the
 * next one on the page, else the one before. null when none is left.
 */
export function focusAfterRemoval(
  before: Comment[],
  after: Comment[],
  goneId: string,
): string | null {
  const ids = (items: Comment[]) =>
    items.flatMap((c) => [c.id, ...(c.replies?.items.map((r) => r.id) ?? [])]);
  const left = new Set(ids(after));
  const order = ids(before);
  const at = order.indexOf(goneId);
  return (
    order.slice(at).find((id) => left.has(id)) ??
    order.slice(0, Math.max(at, 0)).findLast((id) => left.has(id)) ??
    null
  );
}

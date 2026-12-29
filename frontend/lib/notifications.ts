import type { Notification, NotificationPage } from "@/lib/api/client";
import {
  commentReplyAction,
  friendAcceptAction,
  friendRequestAction,
  postCommentAction,
  postLikeAction,
  postLikeWithOthersAction,
  unnamedPeople,
} from "@/lib/copy";

const actions = {
  friend_request: friendRequestAction,
  friend_accept: friendAcceptAction,
  post_comment: postCommentAction,
  comment_reply: commentReplyAction,
} as const;

/** Who did it, and what they did. The two parts together are the full text. */
export function notificationText(n: Notification): { who: string; action: string } {
  if (n.type !== "post_like") {
    return { who: n.actor?.displayName ?? unnamedPeople(1), action: actions[n.type] };
  }
  if (!n.actor) {
    return { who: unnamedPeople(n.actorCount), action: postLikeAction };
  }
  const others = n.actorCount - 1;
  return {
    who: n.actor.displayName,
    action: others > 0 ? postLikeWithOthersAction(others) : postLikeAction,
  };
}

/** The page a notification opens. */
export function notificationHref(n: Notification): string {
  switch (n.type) {
    case "friend_request":
      return "/friends?tab=incoming";
    case "friend_accept":
      return n.actor ? `/u/${n.actor.username}` : "/friends";
    default:
      return `/p/${n.postId}`;
  }
}

type Loaded = {
  items: Notification[];
  /** undefined until the first page is loaded; null after the last one. */
  cursor: string | null | undefined;
};

/**
 * Puts a newly loaded first page on top of the pages that were loaded before.
 * Older notifications stay, unless something between the two may be missing.
 * Then only the new page is left, and "Load more" continues from there.
 */
export function mergeFirstPage(before: Loaded, page: NotificationPage): Loaded {
  const oldest = page.items.at(-1);
  const newestBefore = before.items[0];
  // API times are all UTC and equally long, so they sort as text.
  if (
    page.nextCursor === null ||
    !oldest ||
    !newestBefore ||
    oldest.updatedAt > newestBefore.updatedAt
  ) {
    return { items: page.items, cursor: page.nextCursor };
  }
  const inPage = new Set(page.items.map((n) => n.id));
  // What was newer than the end of the page and is not in it was removed.
  const older = before.items.filter(
    (n) => !inPage.has(n.id) && n.updatedAt <= oldest.updatedAt,
  );
  return older.length === 0
    ? { items: page.items, cursor: page.nextCursor }
    : { items: [...page.items, ...older], cursor: before.cursor };
}

/** Adds the next page. One that moved to the top meanwhile stays there. */
export function appendPage(before: Notification[], page: NotificationPage): Loaded {
  const known = new Set(before.map((n) => n.id));
  return {
    items: [...before, ...page.items.filter((n) => !known.has(n.id))],
    cursor: page.nextCursor,
  };
}

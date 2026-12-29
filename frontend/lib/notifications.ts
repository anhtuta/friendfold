import type { Notification } from "@/lib/api/client";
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

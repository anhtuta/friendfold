import { describe, expect, it } from "vitest";

import type { Notification } from "@/lib/api/client";
import { notificationHref, notificationText } from "@/lib/notifications";
import { makeNotification } from "@/lib/testNotifications";

const post = { postId: "50" };

describe("notification text and target", () => {
  it.each<[string, Partial<Notification>, string]>([
    ["Lan sent you a friend request", { type: "friend_request" }, "/friends?tab=incoming"],
    ["Lan accepted your friend request", { type: "friend_accept" }, "/u/lan"],
    ["Lan liked your post", { type: "post_like", ...post }, "/p/50"],
    ["Lan and 1 other liked your post", { type: "post_like", actorCount: 2, ...post }, "/p/50"],
    ["Lan and 4 others liked your post", { type: "post_like", actorCount: 5, ...post }, "/p/50"],
    ["Someone liked your post", { type: "post_like", actor: null, ...post }, "/p/50"],
    ["3 people liked your post", { type: "post_like", actor: null, actorCount: 3, ...post }, "/p/50"],
    ["Lan commented on your post", { type: "post_comment", commentId: "9", ...post }, "/p/50"],
    ["Lan replied to your comment", { type: "comment_reply", commentId: "9", ...post }, "/p/50"],
  ])("%s", (text, over, href) => {
    const n = makeNotification(over);
    const { who, action } = notificationText(n);
    expect(`${who} ${action}`).toBe(text);
    expect(notificationHref(n)).toBe(href);
  });
});

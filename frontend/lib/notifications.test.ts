import { describe, expect, it } from "vitest";

import type { Notification } from "@/lib/api/client";
import {
  appendPage,
  mergeFirstPage,
  notificationHref,
  notificationText,
} from "@/lib/notifications";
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

/** Notifications by ID, each at the given minute. */
function at(...list: [id: string, minute: number][]): Notification[] {
  return list.map(([id, minute]) =>
    makeNotification({ id, updatedAt: `2026-12-19T09:${String(minute).padStart(2, "0")}:00Z` }),
  );
}

function ids(items: Notification[]): string {
  return items.map((n) => n.id).join("");
}

describe("mergeFirstPage", () => {
  const before = { items: at(["d", 40], ["c", 30], ["b", 20], ["a", 10]), cursor: "after-a" };

  it.each<[string, Notification[], string | null, string, string | null]>([
    ["keeps older pages below a new one", at(["e", 50], ["d", 40]), "x", "edcba", "after-a"],
    ["moves one that is new again to the top", at(["b", 50], ["d", 40]), "x", "bdca", "after-a"],
    ["drops one that was removed", at(["e", 50], ["c", 30]), "x", "ecba", "after-a"],
    ["starts over when some may be missing between", at(["f", 60], ["e", 50]), "x", "fe", "x"],
    ["keeps only the page when it is also the last", at(["e", 50], ["d", 40]), null, "ed", null],
    ["starts over when everything on the page is hidden", [], "x", "", "x"],
  ])("%s", (_name, items, nextCursor, expected, cursor) => {
    const merged = mergeFirstPage(before, { items, nextCursor });
    expect(ids(merged.items)).toBe(expected);
    expect(merged.cursor).toBe(cursor);
  });

  it("is the page itself the first time", () => {
    const page = { items: at(["b", 20], ["a", 10]), nextCursor: "x" };
    expect(mergeFirstPage({ items: [], cursor: undefined }, page)).toEqual({
      items: page.items,
      cursor: "x",
    });
  });
});

describe("appendPage", () => {
  it("leaves out one that is already in the list", () => {
    const before = at(["a", 50], ["c", 30]);
    const merged = appendPage(before, { items: at(["b", 20], ["a", 10]), nextCursor: null });
    expect(ids(merged.items)).toBe("acb");
    expect(merged.items[0]).toBe(before[0]);
    expect(merged.cursor).toBeNull();
  });
});

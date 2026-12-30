import { vi } from "vitest";

import type { Notification } from "@/lib/api/client";
import { jsonResponse } from "@/lib/testRender";

export const lanActor = { id: "2", username: "lan", displayName: "Lan", avatarUrl: null };

/** An unread friend request from Lan, with changes. */
export function makeNotification(over: Partial<Notification> = {}): Notification {
  return {
    id: "1",
    type: "friend_request",
    actor: lanActor,
    actorCount: 1,
    postId: null,
    commentId: null,
    readAt: null,
    updatedAt: "2026-12-19T09:24:00Z",
    ...over,
  };
}

type Reply = Response | Promise<Response>;

/**
 * A notifications API for a stubbed fetch. Tests change `items`, `nextCursor`
 * and `unread`, or replace a function to answer in another way.
 */
export function stubNotificationsApi(items: Notification[] = []) {
  const api = {
    items,
    nextCursor: null as string | null,
    unread: items.filter((n) => n.readAt === null).length,
    list: (): Reply => jsonResponse({ items: api.items, nextCursor: api.nextCursor }),
    /** The page after `nextCursor`. */
    more: (): Reply => jsonResponse({ items: [], nextCursor: null }),
    count: (): Reply => jsonResponse({ unreadCount: api.unread }),
    read: (): Reply => jsonResponse({ unreadCount: api.unread - 1 }),
    readAll: (): Reply => jsonResponse({ unreadCount: 0 }),
    /** Every request, such as "GET /v1/notifications". */
    calls: [] as string[],
  };
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = new URL(String(input));
      api.calls.push(`${init?.method ?? "GET"} ${url.pathname}${url.search}`);
      if (url.pathname === "/v1/notifications") {
        return url.searchParams.has("cursor") ? api.more() : api.list();
      }
      if (url.pathname === "/v1/notifications/unread-count") {
        return api.count();
      }
      if (url.pathname === "/v1/notifications/read-all") {
        return api.readAll();
      }
      if (/^\/v1\/notifications\/\d+\/read$/.test(url.pathname)) {
        return api.read();
      }
      return jsonResponse({ error: { code: "not_found", message: "not found" } }, 404);
    }),
  );
  return api;
}

export function serverError(): Response {
  return jsonResponse({ error: { code: "internal_error", message: "Internal error" } }, 500);
}

/** Makes the tab hidden or visible, as the browser does. */
export function setTabVisible(visible: boolean) {
  Object.defineProperty(document, "visibilityState", {
    configurable: true,
    value: visible ? "visible" : "hidden",
  });
  document.dispatchEvent(new Event("visibilitychange"));
}

/** Stands in for the browser's EventSource, which jsdom does not have. */
export class FakeEventSource extends EventTarget {
  /** Every stream that was opened, oldest first. */
  static all: FakeEventSource[] = [];

  /** Replaces EventSource until the test's globals are restored. */
  static install() {
    FakeEventSource.all = [];
    vi.stubGlobal("EventSource", FakeEventSource);
  }

  static get open() {
    return FakeEventSource.all.filter((s) => !s.closed);
  }

  closed = false;

  constructor(
    readonly url: string,
    readonly init?: EventSourceInit,
  ) {
    super();
    FakeEventSource.all.push(this);
  }

  close() {
    this.closed = true;
  }

  send(data: string) {
    this.dispatchEvent(new MessageEvent("unread", { data }));
  }

  sendCount(unreadCount: number) {
    this.send(JSON.stringify({ unreadCount }));
  }

  fail() {
    this.dispatchEvent(new Event("error"));
  }
}

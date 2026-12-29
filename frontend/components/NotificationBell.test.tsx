import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import {
  bellName,
  markAllReadLabel,
  notificationsEmpty,
  notificationsHeading,
  notificationsLoadError,
  notificationsRateLimited,
  notificationsSaveError,
  retryLabel,
  seeAllNotificationsLabel,
  unreadStatus,
} from "@/lib/copy";
import { lanAuth, minhAuth, signedOutAuth } from "@/lib/testAuth";
import {
  makeNotification,
  serverError,
  setTabVisible,
  stubNotificationsApi,
} from "@/lib/testNotifications";
import { jsonResponse } from "@/lib/testRender";

import { AuthContext, type AuthState } from "./AuthProvider";
import { NotificationBell } from "./NotificationBell";
import { NotificationsProvider } from "./NotificationsProvider";

const listCall = "GET /v1/notifications";
const countCall = "GET /v1/notifications/unread-count";

const request = makeNotification();
const like = makeNotification({ id: "2", type: "post_like", postId: "50", actorCount: 5 });

function tree(auth: AuthState) {
  return (
    <AuthContext.Provider value={auth}>
      <NotificationsProvider>
        <NotificationBell />
      </NotificationsProvider>
    </AuthContext.Provider>
  );
}

function bell(count: number) {
  return screen.findByRole("button", { name: bellName(count) });
}

function tray() {
  return screen.getByRole("region", { name: notificationsHeading });
}

/** Opens the tray once the count is known. */
async function openTray(count: number, auth: AuthState = minhAuth) {
  const user = userEvent.setup();
  const view = render(tree(auth));
  await user.click(await bell(count));
  return { user, view };
}

/** jsdom cannot follow a link. */
function stopNavigation(link: HTMLElement) {
  link.addEventListener("click", (e) => {
    e.preventDefault();
  });
}

function deferred() {
  let resolve: (res: Response) => void = () => {};
  const promise = new Promise<Response>((r) => {
    resolve = r;
  });
  return { promise, resolve };
}

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  setTabVisible(true);
});

describe("NotificationBell", () => {
  it.each([
    [0, null],
    [3, "3"],
    [99, "99"],
    [100, "99+"],
  ])("shows %i unread", async (unread, badge) => {
    stubNotificationsApi().unread = unread;
    render(tree(minhAuth));
    const button = await bell(unread);
    expect(button.textContent).toBe(badge ?? "");
  });

  it("asks for nothing without a user or a username", async () => {
    const api = stubNotificationsApi();
    const { rerender } = render(tree({ ...signedOutAuth }));
    const profile = minhAuth.profile && { ...minhAuth.profile, username: null };
    rerender(tree({ ...minhAuth, profile }));
    expect(api.calls).toEqual([]);
  });

  it("opens the tray without marking anything as read, and closes with Escape", async () => {
    const api = stubNotificationsApi([request, like]);
    const { user } = await openTray(2);
    const links = await within(tray()).findAllByRole("link");
    expect(links.map((link) => link.getAttribute("href"))).toEqual([
      "/friends?tab=incoming",
      "/p/50",
      "/notifications",
    ]);
    expect(links[0]).toHaveTextContent("Unread. Lan sent you a friend request");
    expect(api.calls.filter((c) => c.startsWith("POST"))).toEqual([]);
    await user.tab();
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("region")).not.toBeInTheDocument();
    expect(await bell(2)).toHaveFocus();
  });

  it("marks a notification as read at once when it is opened, and closes the tray", async () => {
    const api = stubNotificationsApi([request, like]);
    const answer = deferred();
    api.read = () => answer.promise;
    const { user } = await openTray(2);
    const link = await screen.findByRole("link", { name: /friend request/ });
    stopNavigation(link);
    await user.click(link);
    expect(screen.queryByRole("region")).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: bellName(1) })).toBeInTheDocument();
    expect(api.calls).toContain("POST /v1/notifications/1/read");
    await act(async () => {
      answer.resolve(jsonResponse({ unreadCount: 1 }));
    });
    expect(screen.getByRole("button", { name: bellName(1) })).toBeInTheDocument();
  });

  it("puts the badge back when marking one as read fails", async () => {
    const api = stubNotificationsApi([request, like]);
    api.read = () => serverError();
    const { user } = await openTray(2);
    const link = await screen.findByRole("link", { name: /friend request/ });
    stopNavigation(link);
    await user.click(link);
    expect(await bell(2)).toBeInTheDocument();
    await user.click(await bell(2));
    expect(await screen.findByRole("link", { name: /^Unread.*Lan sent/ })).toBeInTheDocument();
  });

  it("does not mark a read notification again", async () => {
    const api = stubNotificationsApi([{ ...request, readAt: "2026-12-19T10:00:00Z" }]);
    const { user } = await openTray(0);
    const link = await screen.findByRole("link", { name: /^Lan sent/ });
    stopNavigation(link);
    await user.click(link);
    expect(api.calls.filter((c) => c.startsWith("POST"))).toEqual([]);
  });

  it("marks everything as read at once", async () => {
    const api = stubNotificationsApi([request, like]);
    const { user } = await openTray(2);
    const button = await screen.findByRole("button", { name: markAllReadLabel });
    await user.click(button);
    expect(await bell(0)).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: /^Unread/ })).not.toBeInTheDocument();
    expect(button).toHaveAttribute("aria-disabled", "true");
    expect(button).toHaveFocus();
    await user.click(button);
    expect(api.calls.filter((c) => c === "POST /v1/notifications/read-all")).toHaveLength(1);
  });

  it("puts everything back and says so when marking all as read fails", async () => {
    const api = stubNotificationsApi([request, like]);
    api.readAll = () => serverError();
    const { user } = await openTray(2);
    await user.click(await screen.findByRole("button", { name: markAllReadLabel }));
    expect(await screen.findByRole("alert")).toHaveTextContent(notificationsSaveError);
    expect(await bell(2)).toBeInTheDocument();
    expect(screen.getAllByRole("link", { name: /^Unread/ })).toHaveLength(2);
  });

  it("ignores a list that was loaded while something was being marked as read", async () => {
    const api = stubNotificationsApi([request, like]);
    const { user } = await openTray(2);
    await screen.findAllByRole("link");
    await user.keyboard("{Escape}");

    const slowList = deferred();
    const answer = deferred();
    const list = api.list;
    api.list = () => slowList.promise;
    api.readAll = () => answer.promise;
    await user.click(await bell(2));
    await user.click(screen.getByRole("button", { name: markAllReadLabel }));
    await act(async () => {
      slowList.resolve(jsonResponse({ items: [request, like], nextCursor: null }));
    });
    expect(screen.queryByRole("link", { name: /^Unread/ })).not.toBeInTheDocument();

    api.items = api.items.map((n) => ({ ...n, readAt: "2026-12-19T10:00:00Z" }));
    api.list = list;
    const before = api.calls.filter((c) => c === listCall).length;
    await act(async () => {
      answer.resolve(jsonResponse({ unreadCount: 0 }));
    });
    await waitFor(() => {
      expect(api.calls.filter((c) => c === listCall).length).toBe(before + 1);
    });
    expect(screen.queryByRole("link", { name: /^Unread/ })).not.toBeInTheDocument();
  });

  it("says that there is nothing yet", async () => {
    stubNotificationsApi();
    await openTray(0);
    expect(await screen.findByText(notificationsEmpty)).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: markAllReadLabel })).not.toBeInTheDocument();
  });

  it("shows the latest 20, and links to the rest", async () => {
    const items = Array.from({ length: 21 }, (_, i) =>
      makeNotification({ id: String(i + 1), readAt: "2026-12-20T00:00:00Z" }),
    );
    stubNotificationsApi(items);
    const { user } = await openTray(0);
    expect(await screen.findAllByRole("link", { name: /Lan/ })).toHaveLength(20);
    const all = screen.getByRole("link", { name: seeAllNotificationsLabel });
    expect(all).toHaveAttribute("href", "/notifications");
    stopNavigation(all);
    await user.click(all);
    expect(screen.queryByRole("region")).not.toBeInTheDocument();
  });

  it("does not say so when hidden notifications made the page empty", async () => {
    const api = stubNotificationsApi();
    api.nextCursor = "more";
    await openTray(0);
    await waitFor(() => {
      expect(api.calls).toContain(listCall);
    });
    expect(screen.queryByText(notificationsEmpty)).not.toBeInTheDocument();
  });

  it("offers a retry when the list cannot be loaded", async () => {
    const api = stubNotificationsApi([request]);
    const list = api.list;
    api.list = () => serverError();
    const { user } = await openTray(1);
    expect(await screen.findByText(notificationsLoadError)).toBeInTheDocument();
    api.list = list;
    await user.click(screen.getByRole("button", { name: retryLabel }));
    expect(await screen.findByRole("link", { name: /friend request/ })).toBeInTheDocument();
    expect(screen.queryByText(notificationsLoadError)).not.toBeInTheDocument();
  });

  it("says when there were too many requests", async () => {
    const api = stubNotificationsApi();
    api.list = () => jsonResponse({ error: { code: "rate_limited", message: "Too many" } }, 429);
    await openTray(0);
    expect(await screen.findByText(notificationsRateLimited)).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: retryLabel })).not.toBeInTheDocument();
  });

  it("checks again every 30 seconds, only while the tab is visible", async () => {
    vi.useFakeTimers();
    const api = stubNotificationsApi();
    const counts = () => api.calls.filter((c) => c === countCall).length;
    render(tree(minhAuth));
    await act(() => vi.advanceTimersByTimeAsync(0));
    expect(counts()).toBe(1);

    api.unread = 1;
    await act(() => vi.advanceTimersByTimeAsync(30_000));
    expect(counts()).toBe(2);
    expect(screen.getByRole("button", { name: bellName(1) })).toBeInTheDocument();
    expect(screen.getByRole("status")).toHaveTextContent(unreadStatus(1));

    act(() => {
      setTabVisible(false);
    });
    await act(() => vi.advanceTimersByTimeAsync(120_000));
    expect(counts()).toBe(2);

    act(() => {
      setTabVisible(true);
    });
    await act(() => vi.advanceTimersByTimeAsync(0));
    expect(counts()).toBe(3);
  });

  it("loads an open tray again when the count changes", async () => {
    vi.useFakeTimers();
    const api = stubNotificationsApi([request]);
    render(tree(minhAuth));
    await act(() => vi.advanceTimersByTimeAsync(0));
    fireEvent.click(screen.getByRole("button", { name: bellName(1) }));
    await act(() => vi.advanceTimersByTimeAsync(0));
    expect(screen.getAllByRole("link", { name: /Lan/ })).toHaveLength(1);

    api.items = [like, request];
    api.unread = 2;
    await act(() => vi.advanceTimersByTimeAsync(30_000));
    expect(screen.getAllByRole("link", { name: /Lan/ })).toHaveLength(2);
  });

  it("forgets everything when another person signs in", async () => {
    const api = stubNotificationsApi([request]);
    const { view } = await openTray(1);
    await screen.findByRole("link", { name: /friend request/ });
    api.items = [];
    api.unread = 0;
    view.rerender(tree(lanAuth));
    expect(screen.queryByRole("link", { name: /Lan/ })).not.toBeInTheDocument();
    expect(await bell(0)).toBeInTheDocument();
  });

  it("finds out that the session ended", async () => {
    const api = stubNotificationsApi();
    api.count = () => jsonResponse({ error: { code: "unauthenticated", message: "" } }, 401);
    const refresh = vi.fn(async () => {});
    render(tree({ ...minhAuth, refresh }));
    await waitFor(() => {
      expect(refresh).toHaveBeenCalled();
    });
  });
});

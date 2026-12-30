import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  bellName,
  loadMoreLabel,
  markAllReadLabel,
  notificationsEmpty,
  notificationsHeading,
  notificationsLoadError,
  notificationsMoreError,
  notificationsRateLimited,
  notificationsSaveError,
  retryLabel,
} from "@/lib/copy";
import { minhAuth, signedOutAuth } from "@/lib/testAuth";
import {
  makeNotification,
  serverError,
  setTabVisible,
  stubNotificationsApi,
} from "@/lib/testNotifications";
import { jsonResponse } from "@/lib/testRender";

import { AuthContext, type AuthState } from "./AuthProvider";
import { NotificationBell } from "./NotificationBell";
import { NotificationsPage } from "./NotificationsPage";
import { NotificationsProvider } from "./NotificationsProvider";

const replace = vi.hoisted(() => vi.fn());
vi.mock("next/navigation", () => ({ useRouter: () => ({ replace }) }));

const newest = makeNotification({ id: "3", updatedAt: "2026-12-19T09:30:00Z" });
const middle = makeNotification({
  id: "2",
  type: "post_like",
  postId: "50",
  updatedAt: "2026-12-19T09:20:00Z",
});
const oldest = makeNotification({
  id: "1",
  type: "post_comment",
  postId: "50",
  commentId: "9",
  updatedAt: "2026-12-19T09:10:00Z",
});

function renderPage(auth: AuthState = minhAuth) {
  return render(
    <AuthContext.Provider value={auth}>
      <NotificationsProvider>
        <NotificationBell />
        <NotificationsPage />
      </NotificationsProvider>
    </AuthContext.Provider>,
  );
}

function page() {
  return within(screen.getByRole("main"));
}

function texts(): (string | null)[] {
  return page()
    .getAllByRole("link")
    .map((link) => /(friend request|liked|commented)/.exec(link.textContent ?? "")?.[0] ?? null);
}

beforeEach(() => {
  replace.mockClear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("NotificationsPage", () => {
  it("sends signed-out visitors to log in", () => {
    const api = stubNotificationsApi();
    renderPage(signedOutAuth);
    expect(replace).toHaveBeenCalledWith("/login");
    expect(api.calls).toEqual([]);
  });

  it("loads more, moves the focus to the first new one, and ends", async () => {
    const api = stubNotificationsApi([newest, middle]);
    api.nextCursor = "next";
    api.more = () => jsonResponse({ items: [oldest], nextCursor: null });
    renderPage();
    const user = userEvent.setup();
    await user.click(await page().findByRole("button", { name: loadMoreLabel }));
    expect(await page().findByRole("link", { name: /commented/ })).toHaveFocus();
    expect(texts()).toEqual(["friend request", "liked", "commented"]);
    expect(page().queryByRole("button", { name: loadMoreLabel })).not.toBeInTheDocument();
    expect(api.calls).toContain("GET /v1/notifications?cursor=next");
  });

  it("shows one that moves to the top only once, and keeps the loaded pages", async () => {
    const api = stubNotificationsApi([newest, middle]);
    api.nextCursor = "next";
    api.more = () => jsonResponse({ items: [oldest], nextCursor: "last" });
    renderPage();
    const user = userEvent.setup();
    await user.click(await page().findByRole("button", { name: loadMoreLabel }));
    await page().findByRole("link", { name: /commented/ });

    api.items = [{ ...middle, updatedAt: "2026-12-19T09:40:00Z" }, newest];
    api.unread = 4;
    act(() => {
      setTabVisible(true); // Checks the count now.
    });
    await waitFor(() => {
      expect(texts()).toEqual(["liked", "friend request", "commented"]);
    });
    expect(page().getByRole("button", { name: loadMoreLabel })).toBeInTheDocument();
  });

  it("offers a retry when more cannot be loaded, and keeps the list", async () => {
    const api = stubNotificationsApi([newest]);
    api.nextCursor = "next";
    api.more = () => serverError();
    renderPage();
    const user = userEvent.setup();
    await user.click(await page().findByRole("button", { name: loadMoreLabel }));
    expect(await page().findByRole("alert")).toHaveTextContent(notificationsMoreError);
    expect(texts()).toEqual(["friend request"]);
    api.more = () => jsonResponse({ items: [oldest], nextCursor: null });
    await user.click(page().getByRole("button", { name: retryLabel }));
    await page().findByRole("link", { name: /commented/ });
    expect(page().queryByRole("alert")).not.toBeInTheDocument();
  });

  it("stays in step with the tray", async () => {
    const api = stubNotificationsApi([newest, middle]);
    renderPage();
    const user = userEvent.setup();
    const link = await page().findByRole("link", { name: /^Unread.*friend request/ });
    link.addEventListener("click", (e) => {
      e.preventDefault();
    });
    await user.click(link);
    api.items = [{ ...newest, readAt: "2026-12-19T10:00:00Z" }, middle];
    await user.click(await screen.findByRole("button", { name: bellName(1) }));
    const tray = within(screen.getByRole("region", { name: notificationsHeading }));
    expect(tray.getByRole("link", { name: /^Lan sent/ })).toBeInTheDocument();

    await user.click(tray.getByRole("button", { name: markAllReadLabel }));
    expect(page().queryByRole("link", { name: /^Unread/ })).not.toBeInTheDocument();
    expect(page().getByRole("button", { name: markAllReadLabel })).toHaveAttribute(
      "aria-disabled",
      "true",
    );
  });

  it("marks a page that was loading meanwhile as read too", async () => {
    const api = stubNotificationsApi([newest]);
    api.nextCursor = "next";
    let finish: (res: Response) => void = () => {};
    api.more = () =>
      new Promise((resolve) => {
        finish = resolve;
      });
    renderPage();
    const user = userEvent.setup();
    await user.click(await page().findByRole("button", { name: loadMoreLabel }));
    await user.click(page().getByRole("button", { name: markAllReadLabel }));
    api.more = () =>
      jsonResponse({
        items: [{ ...oldest, readAt: "2026-12-19T10:00:00Z" }],
        nextCursor: null,
      });
    await act(async () => {
      finish(jsonResponse({ items: [oldest], nextCursor: null }));
    });
    expect(await page().findByRole("link", { name: /^Lan commented/ })).toBeInTheDocument();
  });

  it("says when marking all as read failed", async () => {
    const api = stubNotificationsApi([newest]);
    api.readAll = () => serverError();
    renderPage();
    await userEvent.setup().click(await page().findByRole("button", { name: markAllReadLabel }));
    expect(await page().findByRole("alert")).toHaveTextContent(notificationsSaveError);
    expect(page().getByRole("link", { name: /^Unread/ })).toBeInTheDocument();
  });

  it("says that there is nothing yet, but only after the last page", async () => {
    const api = stubNotificationsApi();
    api.nextCursor = "next";
    renderPage();
    const more = await page().findByRole("button", { name: loadMoreLabel });
    expect(page().queryByText(notificationsEmpty)).not.toBeInTheDocument();
    await userEvent.setup().click(more);
    expect(await page().findByText(notificationsEmpty)).toBeInTheDocument();
  });

  it("offers a retry when the page cannot be loaded", async () => {
    const api = stubNotificationsApi([newest]);
    const { list } = api;
    api.list = () => serverError();
    renderPage();
    expect(await page().findByText(notificationsLoadError)).toBeInTheDocument();
    api.list = list;
    await userEvent.setup().click(page().getByRole("button", { name: retryLabel }));
    expect(await page().findByRole("link", { name: /friend request/ })).toBeInTheDocument();
  });

  it("says when there were too many requests", async () => {
    const api = stubNotificationsApi();
    api.list = () => jsonResponse({ error: { code: "rate_limited", message: "x" } }, 429);
    renderPage();
    expect(await page().findByText(notificationsRateLimited)).toBeInTheDocument();
  });
});

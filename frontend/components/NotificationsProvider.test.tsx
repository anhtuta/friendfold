import { act, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { bellName } from "@/lib/copy";
import { lanAuth, minhAuth, signedOutAuth } from "@/lib/testAuth";
import {
  FakeEventSource,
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
const like = makeNotification({ id: "2", type: "post_like", postId: "50", actorCount: 1 });

function tree(auth: AuthState) {
  return (
    <AuthContext.Provider value={auth}>
      <NotificationsProvider>
        <NotificationBell />
      </NotificationsProvider>
    </AuthContext.Provider>
  );
}

const pass = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));

function bell(count: number) {
  return screen.getByRole("button", { name: bellName(count) });
}

/** The stream that is open now. There must be exactly one. */
function stream(): FakeEventSource {
  const [only, ...others] = FakeEventSource.open;
  if (!only || others.length > 0) {
    throw new Error(`${FakeEventSource.open.length} open streams, want 1`);
  }
  return only;
}

async function start(items = [request]) {
  const api = stubNotificationsApi(items);
  const view = render(tree(minhAuth));
  await pass(0);
  return {
    api,
    view,
    calls: (call: string) => api.calls.filter((c) => c === call).length,
  };
}

async function send(count: number) {
  act(() => {
    stream().sendCount(count);
  });
  await pass(0);
}

async function fail() {
  act(() => {
    stream().fail();
  });
  await pass(0);
}

describe("live notifications", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.spyOn(Math, "random").mockReturnValue(1); // the longest delays
    FakeEventSource.install();
  });

  afterEach(() => {
    setTabVisible(true);
    vi.useRealTimers();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("shows each count from the stream, and stops polling", async () => {
    const { calls } = await start();
    expect(stream().url).toBe("http://localhost:8080/v1/notifications/stream");
    expect(stream().init).toEqual({ withCredentials: true });
    await send(2);
    expect(bell(2)).toBeInTheDocument();
    await send(5);
    expect(bell(5)).toBeInTheDocument();
    await pass(120_000);
    expect(calls(countCall)).toBe(1);
    expect(FakeEventSource.all).toHaveLength(1);
  });

  it("keeps polling while the stream sends nothing it understands", async () => {
    const { calls } = await start();
    for (const data of ["nope", "null", '{"unreadCount":"9"}']) {
      act(() => {
        stream().send(data);
      });
    }
    await pass(30_000);
    expect(calls(countCall)).toBe(2);
    expect(bell(1)).toBeInTheDocument();
  });

  it("opens no stream without a user or a username", async () => {
    stubNotificationsApi();
    const view = render(tree(signedOutAuth));
    view.rerender(tree({ ...minhAuth, profile: null }));
    await pass(0);
    expect(FakeEventSource.all).toHaveLength(0);
  });

  it("closes the stream on logout, and opens a new one for the next user", async () => {
    const { view } = await start();
    const first = stream();
    view.rerender(tree(signedOutAuth));
    expect(first.closed).toBe(true);
    expect(FakeEventSource.open).toHaveLength(0);
    view.rerender(tree(lanAuth));
    expect(stream()).not.toBe(first);
    view.unmount();
    expect(FakeEventSource.open).toHaveLength(0);
  });

  it("holds no stream in a hidden tab, and catches up when it is shown", async () => {
    const { api, calls } = await start();
    await send(1);
    act(() => {
      setTabVisible(false);
    });
    expect(FakeEventSource.open).toHaveLength(0);
    await pass(300_000);
    expect(calls(countCall)).toBe(1);
    expect(FakeEventSource.all).toHaveLength(1);

    api.unread = 4;
    act(() => {
      setTabVisible(true);
    });
    await pass(0);
    expect(stream()).toBeDefined();
    expect(bell(4)).toBeInTheDocument();
  });

  it("polls while the stream is down, and stops when it is back", async () => {
    const { api, calls } = await start();
    await send(1);
    await pass(60_000);
    expect(calls(countCall)).toBe(1);

    api.unread = 3;
    await fail();
    expect(bell(3)).toBeInTheDocument();
    expect(calls(countCall)).toBe(2);
    expect(FakeEventSource.open).toHaveLength(0);

    await pass(1_000);
    await send(4);
    expect(bell(4)).toBeInTheDocument();
    await pass(120_000);
    expect(calls(countCall)).toBe(2);
  });

  it("waits longer after each failure, up to a minute", async () => {
    const { calls } = await start();
    for (const seconds of [1, 2, 4, 8, 16, 32, 60, 60]) {
      const before = FakeEventSource.all.length;
      await fail();
      await pass(seconds * 1000 - 1);
      expect(FakeEventSource.all).toHaveLength(before);
      await pass(1);
      expect(FakeEventSource.all).toHaveLength(before + 1);
    }
    // 183 seconds: failed attempts neither stop polling nor add to it.
    expect(calls(countCall)).toBe(1 + 6);

    // A stream that ends at once is still a failure, but a steady one is not.
    await send(1);
    await fail();
    await pass(59_999);
    expect(FakeEventSource.open).toHaveLength(0);
    await pass(1);
    await send(1);
    await pass(30_000);
    await fail();
    await pass(1_000);
    expect(stream()).toBeDefined();
  });

  it("finds out that the session ended when the stream closes", async () => {
    const api = stubNotificationsApi();
    const refresh = vi.fn(async () => {});
    render(tree({ ...minhAuth, refresh }));
    await pass(0);
    await send(0);
    api.count = () => jsonResponse({ error: { code: "unauthenticated", message: "" } }, 401);
    await fail();
    expect(refresh).toHaveBeenCalled();
  });

  it("ignores a poll that started before the stream sent a newer count", async () => {
    const api = stubNotificationsApi();
    let answer: (response: Response) => void = () => {};
    api.count = () =>
      new Promise((resolve) => {
        answer = resolve;
      });
    render(tree(minhAuth));
    await pass(0);
    await send(2);
    answer(jsonResponse({ unreadCount: 1 }));
    await pass(0);
    expect(bell(2)).toBeInTheDocument();
  });

  it("ignores a poll that is answered after a newer one, but not if the newer one failed", async () => {
    const { api } = await start();
    const answers: ((response: Response) => void)[] = [];
    api.count = () =>
      new Promise((resolve) => {
        answers.push(resolve);
      });
    async function showAgain() {
      act(() => {
        setTabVisible(false);
        setTabVisible(true);
      });
      await pass(0);
    }
    async function answer(poll: number, response: Response) {
      answers[poll]?.(response);
      await pass(0);
    }
    await showAgain();
    await showAgain();
    await answer(1, jsonResponse({ unreadCount: 4 }));
    await answer(0, jsonResponse({ unreadCount: 2 }));
    expect(bell(4)).toBeInTheDocument();

    await showAgain();
    await showAgain();
    await answer(3, serverError());
    await answer(2, jsonResponse({ unreadCount: 5 }));
    expect(bell(5)).toBeInTheDocument();
  });

  it("loads an open tray again, even if the count is the same", async () => {
    const { api } = await start([like]);
    await send(1);
    fireEvent.click(bell(1));
    await pass(5_000);
    expect(screen.getByRole("link", { name: /Lan liked/ })).toBeInTheDocument();
    api.items = [{ ...like, actorCount: 3 }];
    await send(1);
    expect(screen.getByRole("link", { name: /Lan and 2 others/ })).toBeInTheDocument();
  });

  it("does not load the tray for every one of many changes", async () => {
    const { api, calls } = await start([like]);
    fireEvent.click(bell(1));
    await pass(10_000);
    const before = calls(listCall);
    for (let i = 0; i < 8; i++) {
      await send(1);
      await pass(500);
    }
    expect(calls(listCall)).toBe(before + 1);
    // The last change is not missed.
    api.items = [{ ...like, actorCount: 9 }];
    await pass(1_000);
    expect(calls(listCall)).toBe(before + 2);
    expect(screen.getByRole("link", { name: /Lan and 8 others/ })).toBeInTheDocument();
    await pass(60_000);
    expect(calls(listCall)).toBe(before + 2);
  });

  it("asks again when the stream and a write disagree", async () => {
    const { api, calls } = await start([request, like]);
    await send(2);
    fireEvent.click(bell(2));
    await pass(0);
    let answer: (response: Response) => void = () => {};
    api.readAll = () =>
      new Promise((resolve) => {
        answer = resolve;
      });
    fireEvent.click(screen.getByRole("button", { name: /Mark all as read/i }));
    await send(1); // Someone new, saved just after everything was read.
    expect(bell(0)).toBeInTheDocument();
    api.unread = 1;
    answer(jsonResponse({ unreadCount: 0 }));
    await pass(0);
    expect(bell(1)).toBeInTheDocument();
    expect(calls(countCall)).toBe(2);
  });

  it("keeps the last count when the stream and polling both fail", async () => {
    const { api } = await start();
    await send(2);
    api.count = serverError;
    await fail();
    await pass(30_000);
    expect(bell(2)).toBeInTheDocument();
  });
});

import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import {
  deletePostLabel,
  feedEmpty,
  feedEndLabel,
  feedFindFriendsLabel,
  feedLoadError,
  feedLoadingLabel,
  feedMoreError,
  loadMoreLabel,
  postOptionsLabel,
  retryLabel,
} from "@/lib/copy";
import type { Post } from "@/lib/api/client";
import type { FeedResult } from "@/lib/loadFeed";
import { minhAuth } from "@/lib/testAuth";
import { makePost } from "@/lib/testPosts";

import { AuthContext, type AuthState } from "./AuthProvider";
import { FeedList } from "./FeedList";

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function stubFetch(...responses: Response[]) {
  const fetchMock = vi.fn<typeof fetch>();
  for (const res of responses) {
    fetchMock.mockResolvedValueOnce(res);
  }
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

const post = (id: string) => makePost({ id, body: `post ${id}` });

function page(ids: string[], nextCursor: string | null): FeedResult {
  return { kind: "ok", viewerId: "1", page: { items: ids.map(post), nextCursor } };
}

function renderFeed(initial: FeedResult, created: Post[] = [], auth: AuthState = minhAuth) {
  return render(
    <AuthContext.Provider value={auth}>
      <FeedList initial={initial} created={created} />
    </AuthContext.Provider>,
  );
}

function shownPosts() {
  return screen.queryAllByRole("article").map((a) => /post \d+/.exec(a.textContent)?.[0]);
}

/** Replaces IntersectionObserver; `reach` reports that the end is in view. */
function stubObserver() {
  const active = new Set<IntersectionObserverCallback>();
  vi.stubGlobal(
    "IntersectionObserver",
    class {
      constructor(private readonly callback: IntersectionObserverCallback) {}
      observe() {
        active.add(this.callback);
      }
      disconnect() {
        active.delete(this.callback);
      }
    },
  );
  return {
    active,
    reach: () =>
      act(async () => {
        for (const callback of [...active]) {
          callback(
            [{ isIntersecting: true } as IntersectionObserverEntry],
            {} as IntersectionObserver,
          );
        }
      }),
  };
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("FeedList", () => {
  it("tells a new user what to do", () => {
    renderFeed(page([], null));
    expect(screen.getByText(feedEmpty, { exact: false })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: feedFindFriendsLabel })).toHaveAttribute("href", "/friends");
    expect(screen.queryByText(feedEndLabel)).not.toBeInTheDocument();
  });

  it("loads the next page near the end, without duplicates", async () => {
    const observer = stubObserver();
    const fetchMock = stubFetch(
      jsonResponse({ items: [post("8"), post("7")], nextCursor: null }),
    );
    renderFeed(page(["9", "8"], "example-cursor"));
    await observer.reach();
    await waitFor(() => {
      expect(shownPosts()).toEqual(["post 9", "post 8", "post 7"]);
    });
    expect(String(fetchMock.mock.calls[0]?.[0])).toMatch(/\/v1\/feed\?cursor=example-cursor$/);
    expect(screen.getByRole("status")).toHaveTextContent(feedEndLabel);
    expect(observer.active.size).toBe(0);
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it("goes on after an empty page that is not the last", async () => {
    const observer = stubObserver();
    stubFetch(
      jsonResponse({ items: [], nextCursor: "example-second" }),
      jsonResponse({ items: [post("1")], nextCursor: null }),
    );
    renderFeed(page([], "example-first"));
    expect(screen.queryByText(feedEmpty, { exact: false })).not.toBeInTheDocument();
    await observer.reach();
    await observer.reach();
    expect(await screen.findByText("post 1")).toBeInTheDocument();
  });

  it("works by keyboard and keeps the focus in place", async () => {
    stubFetch(
      jsonResponse({ items: [post("2")], nextCursor: "example-second" }),
      jsonResponse({ items: [post("1")], nextCursor: null }),
    );
    renderFeed(page(["3"], "example-first"));
    const more = screen.getByRole("button", { name: loadMoreLabel });
    more.focus();
    await userEvent.keyboard("{Enter}");
    expect(await screen.findByText("post 2")).toBeInTheDocument();
    expect(more).toHaveFocus();
    await userEvent.keyboard("{Enter}");
    expect(await screen.findByText("post 1")).toBeInTheDocument();
    // The button is gone, so the message in its place has the focus.
    expect(more).not.toBeInTheDocument();
    expect(screen.getByText(feedEndLabel)).toHaveFocus();
  });

  it("does not take the focus when it loads by itself", async () => {
    const observer = stubObserver();
    stubFetch(jsonResponse({ items: [post("1")], nextCursor: null }));
    renderFeed(page(["2"], "example-cursor"));
    await observer.reach();
    expect(await screen.findByText(feedEndLabel)).toBeInTheDocument();
    expect(document.body).toHaveFocus();
  });

  it("announces loading and sends one request at a time", async () => {
    let respond: (res: Response) => void = () => {};
    const fetchMock = vi.fn<typeof fetch>(
      () =>
        new Promise((resolve) => {
          respond = resolve;
        }),
    );
    vi.stubGlobal("fetch", fetchMock);
    renderFeed(page(["2"], "example-cursor"));
    const more = screen.getByRole("button", { name: loadMoreLabel });
    await userEvent.click(more);
    expect(screen.getByRole("status")).toHaveTextContent(feedLoadingLabel);
    await userEvent.click(more);
    expect(fetchMock).toHaveBeenCalledTimes(1);
    respond(jsonResponse({ items: [post("1")], nextCursor: null }));
    expect(await screen.findByText("post 1")).toBeInTheDocument();
  });

  it("keeps the posts when loading more fails, and retries only when asked", async () => {
    const observer = stubObserver();
    const fetchMock = stubFetch(
      jsonResponse({ error: { code: "internal_error", message: "Internal error" } }, 500),
      jsonResponse({ items: [post("1")], nextCursor: null }),
    );
    renderFeed(page(["2"], "example-cursor"));
    await observer.reach();
    expect(await screen.findByRole("alert")).toHaveTextContent(feedMoreError);
    expect(shownPosts()).toEqual(["post 2"]);
    expect(observer.active.size).toBe(0);
    await userEvent.click(screen.getByRole("button", { name: retryLabel }));
    expect(await screen.findByText("post 1")).toBeInTheDocument();
    expect(String(fetchMock.mock.calls[1]?.[0])).toMatch(/cursor=example-cursor$/);
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("says so when there were too many requests", async () => {
    stubFetch(jsonResponse({ error: { code: "rate_limited", message: "Too many attempts" } }, 429));
    renderFeed(page(["2"], "example-cursor"));
    await userEvent.click(screen.getByRole("button", { name: loadMoreLabel }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Too many attempts");
  });

  it("retries the first page and keeps the focus", async () => {
    stubFetch(jsonResponse({ items: [post("1")], nextCursor: "example-cursor" }));
    renderFeed({ kind: "error" });
    expect(screen.getByRole("alert")).toHaveTextContent(feedLoadError);
    const retry = screen.getByRole("button", { name: retryLabel });
    await userEvent.click(retry);
    expect(await screen.findByText("post 1")).toBeInTheDocument();
    expect(retry).toHaveFocus();
    expect(retry).toHaveTextContent(loadMoreLabel);
  });

  it("checks the session again when it has ended", async () => {
    stubFetch(jsonResponse({ error: { code: "unauthenticated", message: "Authentication required" } }, 401));
    const refresh = vi.fn(async () => {});
    renderFeed(page(["2"], "example-cursor"), [], { ...minhAuth, refresh });
    await userEvent.click(screen.getByRole("button", { name: loadMoreLabel }));
    await waitFor(() => {
      expect(refresh).toHaveBeenCalledOnce();
    });
  });

  it("shows a new post once, even if a loaded page has it too", () => {
    renderFeed(page(["3", "2"], null), [post("3")]);
    expect(shownPosts()).toEqual(["post 3", "post 2"]);
  });

  it("removes a deleted post", async () => {
    stubFetch(new Response(null, { status: 204 }));
    renderFeed(page(["2", "1"], null));
    const first = screen.getByText("post 2").closest("article") as HTMLElement;
    await userEvent.click(within(first).getByRole("button", { name: postOptionsLabel }));
    await userEvent.click(screen.getByRole("button", { name: deletePostLabel }));
    await userEvent.click(screen.getByRole("button", { name: deletePostLabel }));
    await waitFor(() => {
      expect(shownPosts()).toEqual(["post 1"]);
    });
  });
});

import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import {
  composerLabel,
  feedEmpty,
  feedLoadError,
  postSubmitLabel,
  signInLabel,
  signUpLabel,
  tagline,
} from "@/lib/copy";
import type { FeedResult } from "@/lib/loadFeed";
import { lanAuth, minhAuth, signedOutAuth } from "@/lib/testAuth";
import { makePost } from "@/lib/testPosts";

import { AuthContext, type AuthState } from "./AuthProvider";
import { HomePage } from "./HomePage";

const minhId = "193848201234567890";

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

/** Answers in order. The friends card is not in the way: its request fails. */
function stubFetch(...responses: Response[]) {
  const fetchMock = vi.fn<typeof fetch>();
  for (const res of responses) {
    fetchMock.mockResolvedValueOnce(res);
  }
  vi.stubGlobal("fetch", (input: RequestInfo | URL, init?: RequestInit) =>
    String(input).endsWith("/v1/friends")
      ? Promise.reject(new Error("offline"))
      : fetchMock(input, init),
  );
  return fetchMock;
}

function feedOf(...bodies: string[]): FeedResult {
  return {
    kind: "ok",
    viewerId: minhId,
    page: {
      items: bodies.map((body, i) => makePost({ id: String(100 - i), body })),
      nextCursor: null,
    },
  };
}

function home(auth: AuthState, feed: FeedResult) {
  return (
    <AuthContext.Provider value={auth}>
      <HomePage feed={feed} />
    </AuthContext.Provider>
  );
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("HomePage signed out", () => {
  it("shows the welcome page and no feed", () => {
    render(home(signedOutAuth, { kind: "signedOut" }));
    expect(screen.getByRole("heading", { level: 1, name: tagline })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: signInLabel })).toHaveAttribute("href", "/login");
    expect(screen.getByRole("link", { name: signUpLabel })).toHaveAttribute("href", "/signup");
    expect(screen.queryByLabelText(composerLabel)).not.toBeInTheDocument();
    expect(screen.queryByText(feedEmpty, { exact: false })).not.toBeInTheDocument();
  });

  it("hides the feed at once after signing out", () => {
    const { rerender } = render(home(minhAuth, feedOf("private words")));
    expect(screen.getByText("private words")).toBeInTheDocument();
    rerender(home(signedOutAuth, feedOf("private words")));
    expect(screen.queryByText("private words")).not.toBeInTheDocument();
    expect(screen.getByText(tagline)).toBeInTheDocument();
  });
});

describe("HomePage signed in", () => {
  it("shows the server's posts before the browser has checked the session", () => {
    render(home({ ...signedOutAuth, ready: false }, feedOf("from the server")));
    expect(screen.getByText("from the server")).toBeInTheDocument();
    expect(screen.queryByText(tagline)).not.toBeInTheDocument();
  });

  it("adds a new post to the top without a reload", async () => {
    stubFetch(jsonResponse(makePost({ id: "200", body: "newer" }), 201));
    render(home(minhAuth, feedOf("older")));
    await userEvent.type(screen.getByLabelText(composerLabel), "newer");
    await userEvent.click(screen.getByRole("button", { name: postSubmitLabel }));
    const posts = (await screen.findAllByRole("article")).map((a) => a.textContent);
    expect(posts).toHaveLength(2);
    expect(posts[0]).toContain("newer");
    expect(posts[1]).toContain("older");
  });

  it("keeps the composer when the feed fails to load", () => {
    render(home(minhAuth, { kind: "error" }));
    expect(screen.getByRole("alert")).toHaveTextContent(feedLoadError);
    expect(screen.getByLabelText(composerLabel)).toBeInTheDocument();
  });

  it("loads the feed in the browser when the server saw no session", async () => {
    const fetchMock = stubFetch(jsonResponse({ items: [makePost({ body: "mine" })], nextCursor: null }));
    render(home(minhAuth, { kind: "signedOut" }));
    expect(await screen.findByText("mine")).toBeInTheDocument();
    expect(String(fetchMock.mock.calls[0]?.[0])).toMatch(/\/v1\/feed$/);
  });

  it("never shows a feed loaded for someone else", async () => {
    stubFetch(jsonResponse({ items: [makePost({ id: "7", body: "for Lan" })], nextCursor: null }));
    render(home(lanAuth, feedOf("for Minh")));
    expect(screen.queryByText("for Minh")).not.toBeInTheDocument();
    expect(await screen.findByText("for Lan")).toBeInTheDocument();
  });
});

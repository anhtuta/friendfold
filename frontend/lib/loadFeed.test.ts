import { afterEach, describe, expect, it, vi } from "vitest";

import { loadFeed } from "./loadFeed";

const visitor = { sessionId: "example-session", forwardedFor: "203.0.113.9" };
const page = { items: [], nextCursor: null };

/** Answers /v1/auth/me and /v1/feed. */
function respond(me: number, feed: number) {
  return vi.fn<typeof fetch>(async (input) =>
    String(input).endsWith("/v1/auth/me")
      ? new Response(JSON.stringify({ id: "1" }), { status: me })
      : new Response(JSON.stringify(page), { status: feed }),
  );
}

afterEach(() => {
  vi.unstubAllEnvs();
});

describe("loadFeed", () => {
  it("asks the API as the visitor and never caches", async () => {
    vi.stubEnv("API_BASE_URL", "http://api.internal:8080");
    const fetchMock = respond(200, 200);
    expect(await loadFeed(visitor, fetchMock)).toEqual({ kind: "ok", viewerId: "1", page });
    expect(fetchMock.mock.calls.map(([url]) => url)).toEqual([
      "http://api.internal:8080/v1/auth/me",
      "http://api.internal:8080/v1/feed",
    ]);
    for (const [, init] of fetchMock.mock.calls) {
      expect(init?.cache).toBe("no-store");
      const headers = new Headers(init?.headers);
      expect(headers.get("Cookie")).toBe("friendfold_session=example-session");
      expect(headers.get("X-Forwarded-For")).toBe("203.0.113.9");
    }
  });

  it("does not call the API without a session", async () => {
    const fetchMock = respond(200, 200);
    expect(await loadFeed({ sessionId: undefined, forwardedFor: null }, fetchMock)).toEqual({
      kind: "signedOut",
    });
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it.each([
    [401, 401, "signedOut"],
    [200, 401, "signedOut"],
    [200, 429, "error"],
    [200, 500, "error"],
    [500, 200, "error"],
  ])("maps me %i and feed %i to %s", async (me, feed, kind) => {
    expect(await loadFeed(visitor, respond(me, feed))).toEqual({ kind });
  });

  it("is an error when the API is unreachable", async () => {
    const fetchMock = vi.fn<typeof fetch>().mockRejectedValue(new TypeError("fetch failed"));
    expect(await loadFeed(visitor, fetchMock)).toEqual({ kind: "error" });
  });
});

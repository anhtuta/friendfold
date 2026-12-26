import { afterEach, describe, expect, it, vi } from "vitest";

import { loadComments } from "./loadComments";

const visitor = { sessionId: undefined, forwardedFor: null };
const page = { items: [], nextCursor: null };

function respond(status: number) {
  return vi.fn<typeof fetch>(async () => new Response(JSON.stringify(page), { status }));
}

afterEach(() => {
  vi.unstubAllEnvs();
});

describe("loadComments", () => {
  it("asks the API as the visitor and never caches", async () => {
    vi.stubEnv("API_BASE_URL", "http://api.internal:8080");
    const fetchMock = respond(200);
    const signedIn = { sessionId: "example-session", forwardedFor: "203.0.113.9" };
    expect(await loadComments("1", signedIn, fetchMock)).toEqual({ kind: "ok", page });
    const [url, init] = fetchMock.mock.calls[0] ?? [];
    expect(url).toBe("http://api.internal:8080/v1/posts/1/comments");
    expect(init?.cache).toBe("no-store");
    const headers = new Headers(init?.headers);
    expect(headers.get("Cookie")).toBe("friendfold_session=example-session");
    expect(headers.get("X-Forwarded-For")).toBe("203.0.113.9");
  });

  it("works signed out", async () => {
    const fetchMock = respond(200);
    expect(await loadComments("1", visitor, fetchMock)).toEqual({ kind: "ok", page });
    expect(new Headers(fetchMock.mock.calls[0]?.[1]?.headers).has("Cookie")).toBe(false);
  });

  it.each([404, 429, 500])("is an error on %i", async (status) => {
    expect(await loadComments("1", visitor, respond(status))).toEqual({ kind: "error" });
  });

  it("is an error when the API is unreachable, and never asks for a malformed id", async () => {
    const fetchMock = vi.fn<typeof fetch>().mockRejectedValue(new TypeError("fetch failed"));
    expect(await loadComments("1", visitor, fetchMock)).toEqual({ kind: "error" });
    expect(await loadComments("../users/minh", visitor, fetchMock)).toEqual({ kind: "error" });
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });
});

import { afterEach, describe, expect, it, vi } from "vitest";

import { loadPost } from "./loadPost";

const visitor = { sessionId: undefined, forwardedFor: null };

function respond(status: number, body: unknown = {}) {
  return vi.fn<typeof fetch>(
    async () => new Response(JSON.stringify(body), { status }),
  );
}

describe("loadPost", () => {
  afterEach(() => {
    vi.unstubAllEnvs();
  });

  it("asks the API as the visitor and never caches", async () => {
    vi.stubEnv("API_BASE_URL", "http://api.internal:8080");
    const fetchMock = respond(200, { id: "193848201234567893" });
    const result = await loadPost(
      "193848201234567893",
      { sessionId: "example-session", forwardedFor: "203.0.113.9" },
      fetchMock,
    );
    expect(result).toEqual({ kind: "ok", post: { id: "193848201234567893" } });
    const [url, init] = fetchMock.mock.calls[0] ?? [];
    expect(url).toBe("http://api.internal:8080/v1/posts/193848201234567893");
    expect(init?.cache).toBe("no-store");
    const headers = new Headers(init?.headers);
    expect(headers.get("Cookie")).toBe("friendfold_session=example-session");
    expect(headers.get("X-Forwarded-For")).toBe("203.0.113.9");
  });

  it("treats a malformed id as not found without calling the API", async () => {
    const fetchMock = respond(200);
    for (const id of ["abc", "", "1".repeat(21), "../users/minh"]) {
      expect(await loadPost(id, visitor, fetchMock)).toEqual({ kind: "notFound" });
    }
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("maps 404 and 429", async () => {
    expect(await loadPost("1", visitor, respond(404))).toEqual({ kind: "notFound" });
    expect(await loadPost("1", visitor, respond(429))).toEqual({ kind: "rateLimited" });
  });

  it("throws on a server error", async () => {
    await expect(loadPost("1", visitor, respond(500))).rejects.toThrow();
  });
});

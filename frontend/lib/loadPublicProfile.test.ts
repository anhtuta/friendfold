import { afterEach, describe, expect, it, vi } from "vitest";

import { loadPublicProfile } from "./loadPublicProfile";

const visitor = { sessionId: undefined, forwardedFor: null };

function respond(status: number, body: unknown = {}) {
  return vi.fn<typeof fetch>(
    async () => new Response(JSON.stringify(body), { status }),
  );
}

describe("loadPublicProfile", () => {
  afterEach(() => {
    vi.unstubAllEnvs();
  });

  it("calls API_BASE_URL with the visitor's address and session", async () => {
    vi.stubEnv("API_BASE_URL", "http://api.internal:8080");
    vi.stubEnv("NEXT_PUBLIC_API_BASE_URL", "https://api.example.com");
    const fetchMock = respond(200, { username: "minh" });
    const result = await loadPublicProfile(
      "minh",
      { sessionId: "example-session", forwardedFor: "203.0.113.9" },
      fetchMock,
    );
    expect(result).toEqual({ kind: "ok", profile: { username: "minh" } });
    const [url, init] = fetchMock.mock.calls[0] ?? [];
    expect(url).toBe("http://api.internal:8080/v1/users/minh");
    const headers = new Headers(init?.headers);
    expect(headers.get("X-Forwarded-For")).toBe("203.0.113.9");
    expect(headers.get("Cookie")).toBe("friendfold_session=example-session");
  });

  it("sends no forwarded address when there is none", async () => {
    const fetchMock = respond(200);
    await loadPublicProfile("minh", visitor, fetchMock);
    const headers = new Headers(fetchMock.mock.calls[0]?.[1]?.headers);
    expect(headers.has("X-Forwarded-For")).toBe(false);
    expect(headers.has("Cookie")).toBe(false);
  });

  it.each([
    [400, "notFound"],
    [404, "notFound"],
    [429, "rateLimited"],
  ])("maps %i to %s", async (status, kind) => {
    expect(await loadPublicProfile("minh", visitor, respond(status))).toEqual({
      kind,
    });
  });

  it("throws on a server error", async () => {
    await expect(
      loadPublicProfile("minh", visitor, respond(500)),
    ).rejects.toThrow();
  });

  it("does not call the API for an impossible username", async () => {
    const fetchMock = respond(200);
    expect(await loadPublicProfile("a/b", visitor, fetchMock)).toEqual({
      kind: "notFound",
    });
    expect(fetchMock).not.toHaveBeenCalled();
  });
});

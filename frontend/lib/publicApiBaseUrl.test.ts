import { afterEach, describe, expect, it, vi } from "vitest";

import { publicApiBaseUrl } from "./publicApiBaseUrl";

afterEach(() => {
  vi.unstubAllEnvs();
});

describe("publicApiBaseUrl", () => {
  it("defaults to localhost:8080", () => {
    vi.stubEnv("NEXT_PUBLIC_API_BASE_URL", undefined);
    expect(publicApiBaseUrl()).toBe("http://localhost:8080");
    expect(publicApiBaseUrl("  ")).toBe("http://localhost:8080");
  });

  it("uses NEXT_PUBLIC_API_BASE_URL origin", () => {
    vi.stubEnv("NEXT_PUBLIC_API_BASE_URL", "http://127.0.0.1:8080/v1");
    expect(publicApiBaseUrl()).toBe("http://127.0.0.1:8080");
  });

  it("rejects non-http URLs", () => {
    expect(() => publicApiBaseUrl("ftp://example.com")).toThrow(
      /absolute http\(s\)/,
    );
  });

  it("rejects values that are too long", () => {
    expect(() =>
      publicApiBaseUrl(`http://localhost:8080/${"a".repeat(200)}`),
    ).toThrow(/max length/);
  });
});

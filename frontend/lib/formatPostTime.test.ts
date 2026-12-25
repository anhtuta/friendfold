import { describe, expect, it } from "vitest";

import { formatPostTime } from "./formatPostTime";

describe("formatPostTime", () => {
  it("formats in the given locale and time zone", () => {
    expect(formatPostTime("2026-12-13T08:00:00Z", "en-GB", "UTC")).toBe("13 Dec 2026, 08:00");
    expect(formatPostTime("2026-12-13T08:00:00Z", "en-GB", "Asia/Ho_Chi_Minh")).toBe(
      "13 Dec 2026, 15:00",
    );
  });

  it("returns nothing for an invalid date", () => {
    expect(formatPostTime("not a date")).toBe("");
  });
});

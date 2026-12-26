import { describe, expect, it } from "vitest";

import { papers, personPaper } from "./personPaper";

describe("personPaper", () => {
  it("always gives the same person the same paper", () => {
    expect(personPaper("193848201234567890")).toBe(personPaper("193848201234567890"));
  });

  it("tells apart long IDs that differ only in the last digit", () => {
    // As numbers these two are equal, because they are over 2^53.
    expect(personPaper("193848201234567890")).not.toBe(personPaper("193848201234567891"));
  });

  it("spreads people evenly over all papers", () => {
    const counts = new Map<string, number>();
    for (let i = 0; i < 7000; i++) {
      const paper = personPaper(String(BigInt("193848201234567890") + BigInt(i) * BigInt(4194304)));
      counts.set(paper, (counts.get(paper) ?? 0) + 1);
    }
    expect(counts.size).toBe(papers.length);
    for (const count of counts.values()) {
      expect(count).toBeGreaterThan(900);
      expect(count).toBeLessThan(1100);
    }
  });
});

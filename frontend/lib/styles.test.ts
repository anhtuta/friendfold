import { readdirSync, readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

import { describe, expect, it } from "vitest";

const components = path.join(path.dirname(fileURLToPath(import.meta.url)), "../components");

describe("shared styles", () => {
  // Buttons, links, fields and focus rings come from lib/styles.ts and
  // globals.css, so they look the same everywhere.
  it.each([
    ["main button", /(?<!-)\bbg-accent\b/],
    ["link", /\btext-link\b/],
    ["field border", /(?<!hover:)\bborder-field\b/],
    ["focus ring", /(?<!-)focus-visible:outline-focus\b/],
  ])("no component defines its own %s", (_name, pattern) => {
    const wrong = readdirSync(components).filter(
      (file) =>
        !file.includes(".test.") && pattern.test(readFileSync(path.join(components, file), "utf8")),
    );
    expect(wrong).toEqual([]);
  });
});

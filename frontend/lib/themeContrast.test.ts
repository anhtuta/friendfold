import { readdirSync, readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

import { describe, expect, it } from "vitest";

import { papers } from "./personPaper";

const globalsPath = path.join(
  path.dirname(fileURLToPath(import.meta.url)),
  "../app/globals.css",
);

function srgbChannelLuminance(hex: string, start: number): number {
  const channel = parseInt(hex.slice(start, start + 2), 16) / 255;
  // WCAG 2.2 relative luminance (sRGB).
  return channel <= 0.04045
    ? channel / 12.92
    : ((channel + 0.055) / 1.055) ** 2.4;
}

function relativeLuminance(hex: string): number {
  const r = srgbChannelLuminance(hex, 1);
  const g = srgbChannelLuminance(hex, 3);
  const b = srgbChannelLuminance(hex, 5);
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrastRatio(a: string, b: string): number {
  const first = relativeLuminance(a);
  const second = relativeLuminance(b);
  const [higher, lower] = first > second ? [first, second] : [second, first];
  return (higher + 0.05) / (lower + 0.05);
}

function themeColor(css: string, name: string): string {
  const match = css.match(new RegExp(`--color-${name}:\\s*(#[0-9a-fA-F]{6})`));
  const value = match?.[1];
  if (!value) {
    throw new Error(`missing --color-${name} hex in globals.css`);
  }
  return value;
}

const grounds = ["background", "surface", "inset"] as const;

/** WCAG 2.2 AA: each token on every background it is used on. */
const textPairs: Record<string, readonly string[]> = {
  foreground: [...grounds, "raised"],
  muted: [...grounds, "raised"],
  subtle: [...grounds, "raised"],
  link: [...grounds, "raised"],
  // Not on raised: it is too close to the minimum in the light theme.
  danger: grounds,
  success: grounds,
  like: ["background", "surface", "like-surface"],
  "on-accent": ["accent"],
  "on-danger": ["danger"],
};

/** Control borders and focus rings. "border" is decoration and is left out. */
const controlPairs: Record<string, readonly string[]> = {
  field: grounds,
  edge: grounds,
  focus: [...grounds, "raised"],
};

function pairs(table: Record<string, readonly string[]>): [string, string][] {
  return Object.entries(table).flatMap(([token, on]) =>
    on.map((ground): [string, string] => [token, ground]),
  );
}

const css = readFileSync(globalsPath, "utf8");

/** What is between the braces after this heading in globals.css. */
function block(heading: string): string {
  const start = css.indexOf(`${heading} {`);
  const end = css.indexOf("\n}", start);
  if (start === -1 || end === -1) {
    throw new Error(`missing ${heading} in globals.css`);
  }
  return css.slice(start, end);
}

function tokenNames(source: string): (string | undefined)[] {
  return [...source.matchAll(/--color-([\w-]+):/g)].map((match) => match[1]);
}

const themes = { light: block("@theme"), dark: block("@utility theme-dark") };

describe.each(Object.entries(themes))("%s theme tokens", (_theme, source) => {
  function ratio(token: string, ground: string): number {
    return contrastRatio(themeColor(source, token), themeColor(source, ground));
  }

  it.each(pairs(textPairs))("%s text is at least 4.5:1 on %s", (token, ground) => {
    expect(ratio(token, ground)).toBeGreaterThanOrEqual(4.5);
  });

  it.each(pairs(controlPairs))("%s lines are at least 3:1 on %s", (token, ground) => {
    expect(ratio(token, ground)).toBeGreaterThanOrEqual(3);
  });

  it("checks every token except the ones that are only backgrounds or decoration", () => {
    const checked = new Set([
      ...[...pairs(textPairs), ...pairs(controlPairs)].flat(),
      "border",
    ]);
    expect(tokenNames(source).filter((token) => token && !checked.has(token))).toEqual([]);
  });
});

describe("both themes", () => {
  it("have the same tokens", () => {
    expect(tokenNames(themes.dark)).toEqual(tokenNames(themes.light));
  });
});

describe("papers", () => {
  it("keeps initials readable on both tones of every paper", () => {
    const tones = [...css.matchAll(/--paper-(?:light|dark):\s*(#[0-9a-f]{6})/g)].map((m) => m[1]);
    expect(tones).toHaveLength(papers.length * 2);
    for (const tone of tones) {
      expect(contrastRatio(themeColor(themes.light, "on-accent"), tone ?? ""), tone).toBeGreaterThanOrEqual(4.5);
    }
  });
});

describe("accent", () => {
  it("is never used for text or focus rings", () => {
    const root = path.join(path.dirname(globalsPath), "..");
    const files = ["app", "components", "lib"].flatMap((folder) =>
      readdirSync(path.join(root, folder), { recursive: true, encoding: "utf8" })
        .filter((file) => /\.tsx?$/.test(file) && !file.includes(".test."))
        .map((file) => path.join(root, folder, file)),
    );
    const wrong = files.filter((file) =>
      /(text|outline)-accent\b/.test(readFileSync(file, "utf8")),
    );
    expect(wrong).toEqual([]);
  });
});

describe("components", () => {
  it("have no colors of their own, except the logo and the photo viewer", () => {
    const folder = path.join(path.dirname(globalsPath), "../components");
    const withColors = readdirSync(folder).filter(
      (file) =>
        !file.includes(".test.") &&
        /#[0-9a-f]{3,8}\b|\b(?:rgb|hsl|oklch)a?\(/i.test(readFileSync(path.join(folder, file), "utf8")),
    );
    expect(withColors).toEqual(["Logo.tsx", "PhotoViewer.tsx"]);
  });
});

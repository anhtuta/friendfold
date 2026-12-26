import { afterEach, describe, expect, it, vi } from "vitest";

import {
  chooseTheme,
  currentThemeChoice,
  showSavedTheme,
  themeScript,
  themeStorageKey,
} from "./theme";

const html = document.documentElement;

/** What the browser does with the inline script at the top of the page. */
function runThemeScript() {
  new Function(themeScript)();
}

function blockStorage() {
  vi.spyOn(window, "localStorage", "get").mockImplementation(() => {
    throw new DOMException("blocked", "SecurityError");
  });
}

afterEach(() => {
  vi.restoreAllMocks();
  localStorage.clear();
  delete html.dataset.theme;
});

describe("the script at the top of the page", () => {
  it.each(["light", "dark"])("marks the page with a saved %s", (saved) => {
    localStorage.setItem(themeStorageKey, saved);
    runThemeScript();
    expect(html.dataset.theme).toBe(saved);
  });

  it.each([null, "", "blue", "device", "Dark"])("ignores %s", (saved) => {
    if (saved !== null) {
      localStorage.setItem(themeStorageKey, saved);
    }
    runThemeScript();
    expect(html.dataset.theme).toBeUndefined();
  });

  it("follows the device when storage is blocked", () => {
    blockStorage();
    expect(runThemeScript).not.toThrow();
    expect(html.dataset.theme).toBeUndefined();
  });
});

describe("chooseTheme", () => {
  it("shows and saves a choice, and forgets it for the device setting", () => {
    chooseTheme("light");
    expect(currentThemeChoice()).toBe("light");
    expect(localStorage.getItem(themeStorageKey)).toBe("light");
    chooseTheme("device");
    expect(currentThemeChoice()).toBe("device");
    expect(localStorage.getItem(themeStorageKey)).toBeNull();
  });

  it("still shows the choice when storage is blocked", () => {
    blockStorage();
    chooseTheme("dark");
    expect(currentThemeChoice()).toBe("dark");
    showSavedTheme();
    expect(currentThemeChoice()).toBe("dark");
  });
});

describe("showSavedTheme", () => {
  it("rejects an unknown value", () => {
    chooseTheme("dark");
    localStorage.setItem(themeStorageKey, "blue");
    showSavedTheme();
    expect(currentThemeChoice()).toBe("device");
  });
});

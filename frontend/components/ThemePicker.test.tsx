import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it } from "vitest";

import { themeDarkLabel, themeDeviceLabel, themeHeading, themeLightLabel } from "@/lib/copy";
import { themeStorageKey } from "@/lib/theme";

import { ThemePicker } from "./ThemePicker";
import { ThemeSync } from "./ThemeSync";

const html = document.documentElement;

afterEach(() => {
  localStorage.clear();
  delete html.dataset.theme;
});

function radio(name: string) {
  return screen.getByRole("radio", { name });
}

/** Another tab saved a value, or null to remove it. */
function otherTabSaves(value: string | null) {
  if (value === null) {
    localStorage.removeItem(themeStorageKey);
  } else {
    localStorage.setItem(themeStorageKey, value);
  }
  act(() => {
    window.dispatchEvent(new StorageEvent("storage", { key: themeStorageKey, newValue: value }));
  });
}

describe("ThemePicker", () => {
  it("starts with the device setting and applies a choice at once", async () => {
    render(<ThemePicker />);
    expect(screen.getByRole("group", { name: themeHeading })).toBeInTheDocument();
    expect(radio(themeDeviceLabel)).toBeChecked();

    await userEvent.click(radio(themeLightLabel));
    expect(radio(themeLightLabel)).toBeChecked();
    expect(html.dataset.theme).toBe("light");

    await userEvent.click(radio(themeDeviceLabel));
    expect(html.dataset.theme).toBeUndefined();
    expect(localStorage.getItem(themeStorageKey)).toBeNull();
  });

  it("shows the choice that is already on the page", () => {
    html.dataset.theme = "dark";
    render(<ThemePicker />);
    expect(radio(themeDarkLabel)).toBeChecked();
  });

  it("follows a choice made in another tab", () => {
    render(
      <>
        <ThemeSync />
        <ThemePicker />
      </>,
    );
    otherTabSaves("dark");
    expect(html.dataset.theme).toBe("dark");
    expect(radio(themeDarkLabel)).toBeChecked();
    otherTabSaves(null);
    expect(html.dataset.theme).toBeUndefined();
    expect(radio(themeDeviceLabel)).toBeChecked();
  });
});

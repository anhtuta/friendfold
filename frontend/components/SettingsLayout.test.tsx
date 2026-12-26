import { render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { blocksHeading, settingsNavLabel } from "@/lib/copy";

import { SettingsLayout } from "./SettingsLayout";

describe("SettingsLayout", () => {
  it("links to every settings page and marks only the current one", () => {
    render(
      <SettingsLayout current="/settings/blocks" heading={blocksHeading}>
        content
      </SettingsLayout>,
    );
    const menu = within(screen.getByRole("navigation", { name: settingsNavLabel }));
    const links = menu.getAllByRole("link");
    expect(links.map((link) => link.getAttribute("href"))).toEqual([
      "/settings/profile",
      "/settings/blocks",
      "/change-password",
      "/settings/appearance",
    ]);
    expect(links.map((link) => link.getAttribute("aria-current"))).toEqual([
      null,
      "page",
      null,
      null,
    ]);
    expect(screen.getByRole("heading", { level: 1, name: blocksHeading })).toBeInTheDocument();
  });
});

import { screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { appearanceHeading } from "@/lib/copy";
import { minhAuth } from "@/lib/testAuth";
import { renderAs } from "@/lib/testRender";

import { AppearancePage } from "./AppearancePage";

const replace = vi.hoisted(() => vi.fn());

vi.mock("next/navigation", () => ({ useRouter: () => ({ replace }) }));

describe("AppearancePage", () => {
  it("shows the theme choice in the settings menu", () => {
    renderAs(<AppearancePage />, minhAuth);
    expect(screen.getByRole("heading", { level: 1, name: appearanceHeading })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: appearanceHeading })).toHaveAttribute(
      "aria-current",
      "page",
    );
    expect(screen.getAllByRole("radio")).toHaveLength(3);
  });

  it("sends signed-out visitors to sign in", async () => {
    renderAs(<AppearancePage />);
    await waitFor(() => {
      expect(replace).toHaveBeenCalledWith("/login");
    });
    expect(screen.queryByRole("radio")).not.toBeInTheDocument();
  });
});

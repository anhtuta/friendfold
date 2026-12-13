import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import { blocksEmpty, blocksHeading, unblockLabel } from "@/lib/copy";

import { AuthContext, type AuthState } from "./AuthProvider";
import { BlocksPage } from "./BlocksPage";

vi.mock("next/navigation", () => ({
  useRouter: () => ({ replace: vi.fn(), push: vi.fn() }),
}));

afterEach(() => {
  vi.unstubAllGlobals();
});

const signedIn: AuthState = {
  user: {
    id: "1",
    email: "minh@example.com",
    emailVerified: true,
    displayName: "Minh",
  },
  profile: {
    id: "1",
    username: "minh",
    displayName: "Minh",
    bio: "",
    avatarUrl: null,
    coverUrl: null,
    email: "minh@example.com",
    emailVerified: true,
    usernameChangedAt: "2026-11-17T12:00:00Z",
  },
  ready: true,
  connectionFailed: false,
  profileFailed: false,
  refresh: async () => {},
  logout: async () => {},
};

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function renderPage(state: AuthState = signedIn) {
  return render(
    <AuthContext.Provider value={state}>
      <BlocksPage />
    </AuthContext.Provider>,
  );
}

describe("BlocksPage", () => {
  it("shows an empty blocked list", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(jsonResponse({ items: [], nextCursor: null })),
    );
    renderPage();
    expect(
      await screen.findByRole("heading", { level: 1, name: blocksHeading }),
    ).toBeInTheDocument();
    expect(screen.getByText(blocksEmpty)).toBeInTheDocument();
  });

  it("unblocks a user and removes the row", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input);
        const method = init?.method ?? "GET";
        if (method === "DELETE" && url.includes("/v1/blocks/2")) {
          return new Response(null, { status: 204 });
        }
        return jsonResponse({
          items: [
            {
              id: "2",
              username: "lan",
              displayName: "Lan",
              avatarUrl: null,
              blockedAt: "2026-11-30T08:00:00Z",
            },
          ],
          nextCursor: null,
        });
      }),
    );
    renderPage();
    expect(await screen.findByRole("link", { name: "Lan" })).toHaveAttribute(
      "href",
      "/u/lan",
    );
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: unblockLabel }));
    expect(await screen.findByText(blocksEmpty)).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "Lan" })).not.toBeInTheDocument();
  });
});

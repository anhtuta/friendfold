import { render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import {
  friendSignInPrompt,
  profileFriendsEmpty,
  profileFriendsHeading,
  profileFriendsSignIn,
  signInLabel,
} from "@/lib/copy";

import { AuthContext, type AuthState } from "./AuthProvider";
import { ProfileFriends } from "./ProfileFriends";

afterEach(() => {
  vi.unstubAllGlobals();
});

const viewer: AuthState = {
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

const anonymous: AuthState = {
  user: null,
  profile: null,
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

function renderFriends(state: AuthState) {
  return render(
    <AuthContext.Provider value={state}>
      <ProfileFriends username="lan" />
    </AuthContext.Provider>,
  );
}

describe("ProfileFriends", () => {
  it("prompts anonymous viewers to sign in", () => {
    renderFriends(anonymous);
    expect(screen.getByText(profileFriendsSignIn)).toBeInTheDocument();
    expect(screen.getByText(friendSignInPrompt)).toBeInTheDocument();
    const links = screen.getAllByRole("link", { name: signInLabel });
    expect(links.map((link) => link.getAttribute("href"))).toEqual(["/login", "/login"]);
  });

  it("shows an empty friends state", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(
        jsonResponse({ items: [], nextCursor: null, friendCount: 0 }),
      ),
    );
    renderFriends(viewer);
    expect(await screen.findByText(profileFriendsEmpty)).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 2, name: profileFriendsHeading(0) }),
    ).toBeInTheDocument();
  });

  it("shows the heading as plain text, not a link to itself", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(
        jsonResponse({ items: [], nextCursor: null, friendCount: 0 }),
      ),
    );
    renderFriends(viewer);
    const heading = await screen.findByRole("heading", {
      level: 2,
      name: profileFriendsHeading(0),
    });
    expect(within(heading).queryByRole("link")).not.toBeInTheDocument();
    expect(heading.closest("a")).toBeNull();
  });

  it("lists friends of the profile owner", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(
        jsonResponse({
          items: [
            {
              id: "1",
              username: "minh",
              displayName: "Minh",
              avatarUrl: null,
              friendsSince: "2026-11-30T08:01:00Z",
            },
          ],
          nextCursor: null,
          friendCount: 1,
        }),
      ),
    );
    renderFriends(viewer);
    expect(
      await screen.findByRole("heading", { level: 2, name: profileFriendsHeading(1) }),
    ).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Minh" })).toHaveAttribute(
      "href",
      "/u/minh",
    );
  });
});

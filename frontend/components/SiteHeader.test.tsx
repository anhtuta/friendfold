import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import {
  changePasswordLink,
  friendsNavLabel,
  profileNavLabel,
  settingsNavLabel,
  signInLabel,
  signOutLabel,
  signUpLabel,
} from "@/lib/copy";

import { AuthContext, type AuthState } from "./AuthProvider";
import { SiteHeader } from "./SiteHeader";

function renderHeader(state: Partial<AuthState> = {}) {
  const logout = state.logout ?? (async () => {});
  const value: AuthState = {
    user: state.user ?? null,
    profile: state.profile ?? null,
    ready: state.ready ?? true,
    connectionFailed: false,
    profileFailed: false,
    refresh: state.refresh ?? (async () => {}),
    logout,
  };
  return { ...render(
    <AuthContext.Provider value={value}>
      <SiteHeader />
    </AuthContext.Provider>,
  ), logout };
}

describe("SiteHeader", () => {
  it("links to sign-in and sign-up when anonymous", () => {
    renderHeader();
    expect(screen.getByRole("link", { name: signInLabel })).toHaveAttribute(
      "href",
      "/login",
    );
    expect(screen.getByRole("link", { name: signUpLabel })).toHaveAttribute(
      "href",
      "/signup",
    );
    expect(
      screen.queryByRole("link", { name: changePasswordLink }),
    ).not.toBeInTheDocument();
    expect(
      screen.queryByRole("link", { name: friendsNavLabel }),
    ).not.toBeInTheDocument();
  });

  it("signs out the current user", async () => {
    const logout = vi.fn(async () => {});
    renderHeader({
      user: {
        id: "1",
        email: "minh@example.com",
        emailVerified: false,
        displayName: "Minh",
      },
      logout,
    });
    const user = userEvent.setup();
    expect(
      screen.getByRole("link", { name: changePasswordLink }),
    ).toHaveAttribute("href", "/change-password");
    await user.click(screen.getByRole("button", { name: signOutLabel }));
    expect(logout).toHaveBeenCalledTimes(1);
    expect(
      screen.queryByRole("link", { name: profileNavLabel }),
    ).not.toBeInTheDocument();
  });

  it("links to the public profile when a username is set", () => {
    renderHeader({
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
    });
    expect(screen.getByRole("link", { name: profileNavLabel })).toHaveAttribute(
      "href",
      "/u/minh",
    );
    expect(screen.getByRole("link", { name: friendsNavLabel })).toHaveAttribute(
      "href",
      "/friends",
    );
    expect(screen.getByRole("link", { name: settingsNavLabel })).toHaveAttribute(
      "href",
      "/settings/profile",
    );
  });
});

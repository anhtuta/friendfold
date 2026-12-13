import { render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("next/navigation", () => ({
  useRouter: () => ({ refresh: vi.fn(), replace: vi.fn(), push: vi.fn() }),
}));

import type { PublicProfile } from "@/lib/api/client";
import {
  friendSignInPrompt,
  profileFriendsSignIn,
  profileNotFoundBody,
  profileNotFoundHeading,
  profilePostsEmpty,
} from "@/lib/copy";

import { AuthContext, type AuthState } from "./AuthProvider";
import { ProfilePage } from "./ProfilePage";

const minh: PublicProfile = {
  id: "193848201234567890",
  username: "minh",
  displayName: "Minh",
  bio: "Into the fold of friends.",
  avatarUrl: null,
  coverUrl: null,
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

beforeEach(() => {
  vi.stubGlobal(
    "fetch",
    vi.fn<typeof fetch>(
      async () =>
        new Response(JSON.stringify({ items: [], nextCursor: null }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        }),
    ),
  );
});

afterEach(() => {
  vi.unstubAllGlobals();
});

function renderProfile(profile: PublicProfile | null) {
  return render(
    <AuthContext.Provider value={anonymous}>
      <ProfilePage profile={profile} />
    </AuthContext.Provider>,
  );
}

describe("ProfilePage", () => {
  it("shows name, handle, bio, and empty posts", () => {
    renderProfile(minh);
    expect(
      screen.getByRole("heading", { level: 1, name: "Minh" }),
    ).toBeInTheDocument();
    expect(screen.getByText("@minh")).toBeInTheDocument();
    expect(screen.getByText("Into the fold of friends.")).toBeInTheDocument();
    expect(screen.getByRole("img", { name: "Minh" })).toBeInTheDocument();
    expect(screen.queryByText(/minh@example.com/)).not.toBeInTheDocument();
    expect(screen.queryByText(/email/i)).not.toBeInTheDocument();
    expect(screen.getByText(friendSignInPrompt)).toBeInTheDocument();
    expect(screen.getByText(profileFriendsSignIn)).toBeInTheDocument();
  });

  it("lists posts, with an empty state", async () => {
    renderProfile(minh);
    expect(await screen.findByText(profilePostsEmpty)).toBeInTheDocument();
  });

  it("renders a 404 state for a missing user", () => {
    renderProfile(null);
    expect(
      screen.getByRole("heading", { level: 1, name: profileNotFoundHeading }),
    ).toBeInTheDocument();
    expect(screen.getByText(profileNotFoundBody)).toBeInTheDocument();
    expect(screen.queryByText(profilePostsEmpty)).not.toBeInTheDocument();
  });

  it("uses the photo alt text when an avatar is present", () => {
    renderProfile({
      ...minh,
      avatarUrl: "http://localhost:8080/v1/media/profile/1/avatar/example-object.jpg",
      coverUrl: "http://localhost:8080/v1/media/profile/1/cover/example-object.jpg",
    });
    expect(screen.getByRole("img", { name: "Minh" })).toHaveAttribute(
      "src",
      "http://localhost:8080/v1/media/profile/1/avatar/example-object.jpg",
    );
    expect(
      screen.getByRole("img", { name: "Minh's cover photo" }),
    ).toBeInTheDocument();
  });
});

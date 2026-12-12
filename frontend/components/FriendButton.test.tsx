import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import type { Relationship } from "@/lib/api/client";
import {
  acceptFriendLabel,
  addFriendLabel,
  blockConfirm,
  blockKeepLabel,
  blockLabel,
  cancelRequestLabel,
  declineFriendLabel,
  friendSignInPrompt,
  friendsStatusLabel,
  requestedLabel,
  signInLabel,
  unfriendConfirm,
  unfriendKeepLabel,
  unfriendLabel,
} from "@/lib/copy";

import { AuthContext, type AuthState } from "./AuthProvider";
import { FriendButton } from "./FriendButton";

vi.mock("next/navigation", () => ({
  useRouter: () => ({ refresh: vi.fn(), replace: vi.fn(), push: vi.fn() }),
}));

afterEach(() => {
  vi.unstubAllGlobals();
});

const viewer = {
  id: "1",
  email: "minh@example.com",
  emailVerified: true,
  displayName: "Minh",
};

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function stubRelationshipThen(status: Relationship["status"], requestId: string | null = null) {
  const rel: Relationship = { status, friendCount: 0, requestId };
  vi.stubGlobal(
    "fetch",
    vi.fn().mockResolvedValue(jsonResponse(rel)),
  );
}

function renderButton(state: Partial<AuthState> = {}) {
  const value: AuthState = {
    user: state.user === undefined ? viewer : state.user,
    profile: state.profile ?? null,
    ready: state.ready ?? true,
    connectionFailed: false,
    profileFailed: false,
    refresh: state.refresh ?? (async () => {}),
    logout: state.logout ?? (async () => {}),
  };
  return render(
    <AuthContext.Provider value={value}>
      <FriendButton username="lan" userId="2" />
    </AuthContext.Provider>,
  );
}

describe("FriendButton", () => {
  it("prompts anonymous viewers to sign in", () => {
    renderButton({ user: null });
    expect(screen.getByText(friendSignInPrompt)).toBeInTheDocument();
    expect(screen.getByRole("link", { name: signInLabel })).toHaveAttribute(
      "href",
      "/login",
    );
  });

  it("hides actions on the viewer's own profile", async () => {
    stubRelationshipThen("self");
    renderButton();
    await waitFor(() => {
      expect(screen.queryByRole("button")).not.toBeInTheDocument();
    });
  });

  it("sends a friend request from none", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(
        jsonResponse({ status: "none", friendCount: 0, requestId: null }),
      )
      .mockResolvedValueOnce(
        jsonResponse({
          id: "10",
          from: { id: "1", username: "minh", displayName: "Minh", avatarUrl: null },
          to: { id: "2", username: "lan", displayName: "Lan", avatarUrl: null },
          status: "pending",
          createdAt: "2026-11-30T08:00:00Z",
          respondedAt: null,
        }),
      )
      .mockResolvedValueOnce(
        jsonResponse({ status: "outgoing", friendCount: 0, requestId: "10" }),
      );
    vi.stubGlobal("fetch", fetchMock);
    renderButton();
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: addFriendLabel }));
    expect(await screen.findByRole("button", { name: cancelRequestLabel })).toHaveTextContent(
      requestedLabel,
    );
    expect(fetchMock).toHaveBeenCalled();
  });

  it("shows accept and decline for incoming requests", async () => {
    stubRelationshipThen("incoming", "10");
    renderButton();
    expect(await screen.findByRole("button", { name: acceptFriendLabel })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: declineFriendLabel })).toBeInTheDocument();
  });

  it("accepts an incoming request", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(
        jsonResponse({ status: "incoming", friendCount: 0, requestId: "10" }),
      )
      .mockResolvedValueOnce(
        jsonResponse({
          id: "10",
          from: { id: "2", username: "lan", displayName: "Lan", avatarUrl: null },
          to: { id: "1", username: "minh", displayName: "Minh", avatarUrl: null },
          status: "accepted",
          createdAt: "2026-11-30T08:00:00Z",
          respondedAt: "2026-11-30T08:01:00Z",
        }),
      )
      .mockResolvedValueOnce(
        jsonResponse({ status: "friends", friendCount: 1, requestId: null }),
      );
    vi.stubGlobal("fetch", fetchMock);
    renderButton();
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: acceptFriendLabel }));
    expect(await screen.findByRole("button", { name: friendsStatusLabel })).toBeInTheDocument();
  });

  it("asks for confirmation before unfriending", async () => {
    stubRelationshipThen("friends");
    renderButton();
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: friendsStatusLabel }));
    expect(screen.getByText(unfriendConfirm)).toBeInTheDocument();
    expect(screen.getByRole("button", { name: unfriendLabel })).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: unfriendKeepLabel }));
    expect(screen.queryByText(unfriendConfirm)).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: friendsStatusLabel })).toBeInTheDocument();
  });

  it("asks for confirmation before blocking", async () => {
    stubRelationshipThen("none");
    renderButton();
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: blockLabel }));
    expect(screen.getByText(blockConfirm)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: blockKeepLabel }));
    expect(screen.queryByText(blockConfirm)).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: addFriendLabel })).toBeInTheDocument();
  });
});

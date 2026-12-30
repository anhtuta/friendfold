import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const replace = vi.fn();
vi.mock("next/navigation", () => ({
  usePathname: () => "/settings/blocks",
  useRouter: () => ({ replace, push: vi.fn(), refresh: vi.fn() }),
}));

import {
  accountMenuLabel,
  bioLabel,
  blocksEmpty,
  connectionErrorBody,
  headerNotConnected,
  profileLoadFailed,
  retryLabel,
  signInLabel,
  signOutFailed,
  signOutLabel,
} from "@/lib/copy";

import { AuthProvider, useAuth } from "./AuthProvider";
import { BlocksPage } from "./BlocksPage";
import { NotificationsProvider } from "./NotificationsProvider";
import { SettingsProfileForm } from "./SettingsProfileForm";
import { SiteHeader } from "./SiteHeader";

const user = {
  id: "1",
  email: "minh@example.com",
  emailVerified: true,
  displayName: "Minh",
};
const profile = {
  ...user,
  username: "minh",
  bio: "Hello",
  avatarUrl: null,
  coverUrl: null,
  usernameChangedAt: null,
};

type Reply = { status: number; body?: unknown } | "network";
let replies: Record<string, Reply>;

beforeEach(() => {
  replace.mockClear();
  replies = {
    "/v1/auth/me": { status: 200, body: user },
    "/v1/me/profile": { status: 200, body: profile },
    "/v1/auth/logout": { status: 204 },
    "/v1/notifications/unread-count": { status: 200, body: { unreadCount: 0 } },
    "/v1/blocks": { status: 200, body: { items: [], nextCursor: null } },
  };
  vi.stubGlobal("fetch", async (input: string) => {
    const reply = replies[new URL(input).pathname] ?? { status: 404 };
    if (reply === "network") {
      throw new TypeError("Failed to fetch");
    }
    return new Response(
      reply.body === undefined ? null : JSON.stringify(reply.body),
      { status: reply.status },
    );
  });
});

afterEach(() => {
  vi.unstubAllGlobals();
});

function RefreshButton() {
  const { refresh } = useAuth();
  return (
    <button type="button" onClick={() => void refresh()}>
      refresh now
    </button>
  );
}

function renderApp(page: React.ReactNode = <BlocksPage />) {
  render(
    <AuthProvider>
      <NotificationsProvider>
        <SiteHeader />
        <RefreshButton />
        {page}
      </NotificationsProvider>
    </AuthProvider>,
  );
}

async function openAccountMenu() {
  await userEvent.click(await screen.findByRole("button", { name: accountMenuLabel }));
  return screen.getByRole("button", { name: signOutLabel });
}

describe("AuthProvider", () => {
  it.each<[string, Reply]>([
    ["a network error", "network"],
    ["a server error", { status: 500 }],
  ])("offers a retry, not a redirect, on %s", async (_, reply) => {
    replies["/v1/auth/me"] = reply;
    renderApp();
    expect(await screen.findByText(connectionErrorBody)).toBeInTheDocument();
    expect(screen.getByText(headerNotConnected)).toBeInTheDocument();
    expect(
      screen.queryByRole("link", { name: signInLabel }),
    ).not.toBeInTheDocument();
    expect(replace).not.toHaveBeenCalled();

    replies["/v1/auth/me"] = { status: 200, body: user };
    const [retry] = screen.getAllByRole("button", { name: retryLabel });
    if (!retry) {
      throw new Error("no retry button");
    }
    await userEvent.click(retry);
    expect(await screen.findByText(blocksEmpty)).toBeInTheDocument();
    expect(screen.queryByText(connectionErrorBody)).not.toBeInTheDocument();
    expect(replace).not.toHaveBeenCalled();
  });

  it("redirects to sign-in on a 401", async () => {
    replies["/v1/auth/me"] = { status: 401 };
    renderApp();
    await waitFor(() => expect(replace).toHaveBeenCalledWith("/login"));
    expect(screen.getByRole("link", { name: signInLabel })).toBeInTheDocument();
  });

  it("keeps the user and profile when a later refresh fails", async () => {
    renderApp(<SettingsProfileForm />);
    expect(await screen.findByLabelText(bioLabel)).toHaveValue("Hello");
    replies["/v1/auth/me"] = "network";
    await userEvent.click(screen.getByRole("button", { name: "refresh now" }));
    replies["/v1/auth/me"] = { status: 200, body: user };
    replies["/v1/me/profile"] = { status: 500 };
    await userEvent.click(screen.getByRole("button", { name: "refresh now" }));
    expect(screen.getByLabelText(bioLabel)).toHaveValue("Hello");
    expect(screen.getByRole("button", { name: accountMenuLabel })).toBeInTheDocument();
    expect(replace).not.toHaveBeenCalled();
  });

  it("shows an error when only the profile fails to load", async () => {
    replies["/v1/me/profile"] = { status: 500 };
    renderApp(<SettingsProfileForm />);
    expect(await screen.findByText(profileLoadFailed)).toBeInTheDocument();
    replies["/v1/me/profile"] = { status: 200, body: profile };
    await userEvent.click(screen.getByRole("button", { name: retryLabel }));
    expect(await screen.findByLabelText(bioLabel)).toHaveValue("Hello");
  });

  it.each<[string, Reply]>([
    ["a network error", "network"],
    ["a server error", { status: 500 }],
  ])("stays signed in when signing out hits %s", async (_, reply) => {
    renderApp();
    const signOut = await openAccountMenu();
    replies["/v1/auth/logout"] = reply;
    await userEvent.click(signOut);
    expect(await screen.findByRole("alert")).toHaveTextContent(signOutFailed);
    expect(screen.getByRole("button", { name: accountMenuLabel })).toBeInTheDocument();
    expect(replace).not.toHaveBeenCalled();

    replies["/v1/auth/logout"] = { status: 204 };
    await userEvent.click(await openAccountMenu());
    expect(
      await screen.findByRole("link", { name: signInLabel }),
    ).toBeInTheDocument();
    expect(screen.queryByText(signOutFailed)).not.toBeInTheDocument();
  });

  it("signs out when the server says there is no session", async () => {
    renderApp();
    const signOut = await openAccountMenu();
    replies["/v1/auth/logout"] = { status: 401 };
    await userEvent.click(signOut);
    expect(
      await screen.findByRole("link", { name: signInLabel }),
    ).toBeInTheDocument();
  });
});

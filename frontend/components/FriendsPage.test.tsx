import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useSyncExternalStore } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  acceptFriendLabel,
  cancelRequestLabel,
  declineFriendLabel,
  friendsEmpty,
  friendsHeading,
  friendsTabLabel,
  incomingEmpty,
  incomingTabLabel,
  outgoingEmpty,
  outgoingTabLabel,
  unfriendConfirm,
  unfriendKeepLabel,
  unfriendLabel,
} from "@/lib/copy";

import { AuthContext, type AuthState } from "./AuthProvider";
import { FriendsPage } from "./FriendsPage";
import { NotificationsProvider } from "./NotificationsProvider";

// Next.js updates useSearchParams when the history changes. So does this.
const urlChanged = "test:url-changed";
vi.mock("next/navigation", () => ({
  useRouter: () => ({ replace: vi.fn(), push: vi.fn() }),
  useSearchParams: () => {
    const search = useSyncExternalStore(
      (onChange) => {
        window.addEventListener(urlChanged, onChange);
        return () => {
          window.removeEventListener(urlChanged, onChange);
        };
      },
      () => window.location.search,
    );
    return new URLSearchParams(search);
  },
}));

const replaceState = window.history.replaceState.bind(window.history);

function visit(url: string) {
  replaceState(null, "", url);
  window.dispatchEvent(new Event(urlChanged));
}

beforeEach(() => {
  visit("/friends");
  vi.spyOn(window.history, "replaceState").mockImplementation((_data, _unused, url) => {
    visit(String(url));
  });
});

afterEach(() => {
  vi.restoreAllMocks();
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

const lan = {
  id: "2",
  username: "lan",
  displayName: "Lan",
  avatarUrl: null,
};

const minh = {
  id: "1",
  username: "minh",
  displayName: "Minh",
  avatarUrl: null,
};

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function emptyLists() {
  return {
    friends: jsonResponse({ items: [], nextCursor: null, friendCount: 0 }),
    incoming: jsonResponse({ items: [], nextCursor: null }),
    outgoing: jsonResponse({ items: [], nextCursor: null }),
  };
}

function stubLists(opts?: {
  friends?: Response;
  incoming?: Response;
  outgoing?: Response;
  extra?: Response[];
}) {
  const empty = emptyLists();
  const friends = opts?.friends ?? empty.friends;
  const incoming = opts?.incoming ?? empty.incoming;
  const outgoing = opts?.outgoing ?? empty.outgoing;
  const extra = opts?.extra ?? [];
  const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
    const url = String(input);
    if (url.includes("/v1/friend-requests?box=incoming")) {
      return incoming.clone();
    }
    if (url.includes("/v1/friend-requests?box=outgoing")) {
      return outgoing.clone();
    }
    if (url.includes("/v1/friends") && !url.includes("/v1/friends/")) {
      return friends.clone();
    }
    const next = extra.shift();
    if (next) {
      return next;
    }
    return jsonResponse({ error: { code: "not_found", message: "not found" } }, 404);
  });
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

function renderPage(state: AuthState = signedIn) {
  return render(
    <AuthContext.Provider value={state}>
      <NotificationsProvider>
        <FriendsPage />
      </NotificationsProvider>
    </AuthContext.Provider>,
  );
}

describe("FriendsPage", () => {
  it("shows empty states on each tab", async () => {
    stubLists();
    renderPage();
    expect(await screen.findByText(friendsEmpty)).toBeInTheDocument();
    const user = userEvent.setup();
    await user.click(screen.getByRole("tab", { name: incomingTabLabel }));
    expect(await screen.findByText(incomingEmpty)).toBeInTheDocument();
    await user.click(screen.getByRole("tab", { name: outgoingTabLabel }));
    expect(await screen.findByText(outgoingEmpty)).toBeInTheDocument();
  });

  it("accepts an incoming request and moves to the Friends tab", async () => {
    const incoming = jsonResponse({
      items: [
        {
          id: "10",
          from: lan,
          to: minh,
          status: "pending",
          createdAt: "2026-11-30T08:00:00Z",
          respondedAt: null,
        },
      ],
      nextCursor: null,
    });
    const accepted = jsonResponse({
      id: "10",
      from: lan,
      to: minh,
      status: "accepted",
      createdAt: "2026-11-30T08:00:00Z",
      respondedAt: "2026-11-30T08:01:00Z",
    });
    const friendsAfter = jsonResponse({
      items: [
        {
          ...lan,
          friendsSince: "2026-11-30T08:01:00Z",
        },
      ],
      nextCursor: null,
      friendCount: 1,
    });
    let acceptedOnce = false;
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input);
        const method = init?.method ?? "GET";
        if (method === "POST" && url.includes("/v1/friend-requests/10/accept")) {
          acceptedOnce = true;
          return accepted;
        }
        if (url.includes("/v1/friend-requests?box=incoming")) {
          return incoming.clone();
        }
        if (url.includes("/v1/friend-requests?box=outgoing")) {
          return jsonResponse({ items: [], nextCursor: null });
        }
        if (url.includes("/v1/friends") && !url.includes("/v1/friends/")) {
          return acceptedOnce
            ? friendsAfter.clone()
            : jsonResponse({ items: [], nextCursor: null, friendCount: 0 });
        }
        return jsonResponse({ error: { code: "not_found", message: "not found" } }, 404);
      }),
    );
    renderPage();
    const user = userEvent.setup();
    await user.click(await screen.findByRole("tab", { name: incomingTabLabel }));
    expect(await screen.findByText("Lan")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: acceptFriendLabel }));
    expect(await screen.findByRole("tab", { name: friendsTabLabel })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    expect(await screen.findByRole("link", { name: "Lan" })).toHaveAttribute("href", "/u/lan");
    expect(screen.queryByText(incomingEmpty)).not.toBeInTheDocument();
  });

  it("declines an incoming request without adding a friend", async () => {
    const incoming = jsonResponse({
      items: [
        {
          id: "10",
          from: lan,
          to: minh,
          status: "pending",
          createdAt: "2026-11-30T08:00:00Z",
          respondedAt: null,
        },
      ],
      nextCursor: null,
    });
    const declined = jsonResponse({
      id: "10",
      from: lan,
      to: minh,
      status: "declined",
      createdAt: "2026-11-30T08:00:00Z",
      respondedAt: "2026-11-30T08:01:00Z",
    });
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input);
        const method = init?.method ?? "GET";
        if (method === "POST" && url.includes("/v1/friend-requests/10/decline")) {
          return declined;
        }
        if (url.includes("/v1/friend-requests?box=incoming")) {
          return incoming.clone();
        }
        if (url.includes("/v1/friend-requests?box=outgoing")) {
          return jsonResponse({ items: [], nextCursor: null });
        }
        if (url.includes("/v1/friends") && !url.includes("/v1/friends/")) {
          return jsonResponse({ items: [], nextCursor: null, friendCount: 0 });
        }
        return jsonResponse({ error: { code: "not_found", message: "not found" } }, 404);
      }),
    );
    renderPage();
    const user = userEvent.setup();
    await user.click(await screen.findByRole("tab", { name: incomingTabLabel }));
    await user.click(await screen.findByRole("button", { name: declineFriendLabel }));
    expect(await screen.findByText(incomingEmpty)).toBeInTheDocument();
    await user.click(screen.getByRole("tab", { name: friendsTabLabel }));
    expect(screen.getByText(friendsEmpty)).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "Lan" })).not.toBeInTheDocument();
  });

  it("cancels an outgoing request", async () => {
    const outgoing = jsonResponse({
      items: [
        {
          id: "11",
          from: minh,
          to: lan,
          status: "pending",
          createdAt: "2026-11-30T08:00:00Z",
          respondedAt: null,
        },
      ],
      nextCursor: null,
    });
    const cancelled = jsonResponse({
      id: "11",
      from: minh,
      to: lan,
      status: "cancelled",
      createdAt: "2026-11-30T08:00:00Z",
      respondedAt: "2026-11-30T08:01:00Z",
    });
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input);
        const method = init?.method ?? "GET";
        if (method === "POST" && url.includes("/v1/friend-requests/11/cancel")) {
          return cancelled;
        }
        if (url.includes("/v1/friend-requests?box=incoming")) {
          return jsonResponse({ items: [], nextCursor: null });
        }
        if (url.includes("/v1/friend-requests?box=outgoing")) {
          return outgoing.clone();
        }
        if (url.includes("/v1/friends") && !url.includes("/v1/friends/")) {
          return jsonResponse({ items: [], nextCursor: null, friendCount: 0 });
        }
        return jsonResponse({ error: { code: "not_found", message: "not found" } }, 404);
      }),
    );
    renderPage();
    const user = userEvent.setup();
    await user.click(await screen.findByRole("tab", { name: outgoingTabLabel }));
    expect(await screen.findByRole("link", { name: "Lan" })).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: cancelRequestLabel }));
    expect(await screen.findByText(outgoingEmpty)).toBeInTheDocument();
  });

  it("asks for confirmation before unfriending", async () => {
    stubLists({
      friends: jsonResponse({
        items: [{ ...lan, friendsSince: "2026-11-30T08:01:00Z" }],
        nextCursor: null,
        friendCount: 1,
      }),
    });
    renderPage();
    const user = userEvent.setup();
    expect(await screen.findByRole("link", { name: "Lan" })).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: unfriendLabel }));
    expect(screen.getByText(unfriendConfirm)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: unfriendKeepLabel }));
    expect(screen.queryByText(unfriendConfirm)).not.toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Lan" })).toBeInTheDocument();
  });

  it("opens the tab in the URL, and keeps the URL in step", async () => {
    visit("/friends?tab=incoming");
    stubLists();
    renderPage();
    const incoming = await screen.findByRole("tab", { name: incomingTabLabel });
    expect(incoming).toHaveAttribute("aria-selected", "true");
    const user = userEvent.setup();
    await user.click(screen.getByRole("tab", { name: outgoingTabLabel }));
    expect(window.location.search).toBe("?tab=outgoing");
    await user.click(screen.getByRole("tab", { name: friendsTabLabel }));
    expect(window.location.search).toBe("");
    // As when a friend request notification is opened on this page.
    act(() => {
      visit("/friends?tab=incoming");
    });
    expect(incoming).toHaveAttribute("aria-selected", "true");
  });

  it("shows Friends for an unknown tab", async () => {
    visit("/friends?tab=nope");
    stubLists();
    renderPage();
    expect(await screen.findByRole("tab", { name: friendsTabLabel })).toHaveAttribute(
      "aria-selected",
      "true",
    );
  });

  it("renders the friends heading", async () => {
    stubLists();
    renderPage();
    expect(
      await screen.findByRole("heading", { level: 1, name: friendsHeading }),
    ).toBeInTheDocument();
  });
});

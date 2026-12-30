import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  accountMenuLabel,
  authLoadingLabel,
  bellName,
  changePasswordLink,
  friendsNavLabel,
  headerNotConnected,
  homeNavLabel,
  mainNavLabel,
  profileNavLabel,
  retryLabel,
  settingsNavLabel,
  signInLabel,
  signOutFailed,
  signOutLabel,
  signUpLabel,
} from "@/lib/copy";
import { minhAuth, signedOutAuth } from "@/lib/testAuth";
import { stubNotificationsApi } from "@/lib/testNotifications";

import { AuthContext, type AuthState } from "./AuthProvider";
import { NotificationsProvider } from "./NotificationsProvider";
import { SiteHeader } from "./SiteHeader";

const nav = vi.hoisted(() => ({ pathname: "/" }));

vi.mock("next/navigation", () => ({ usePathname: () => nav.pathname }));

function renderHeader(state: AuthState) {
  return render(
    <AuthContext.Provider value={state}>
      <NotificationsProvider>
        <SiteHeader />
      </NotificationsProvider>
    </AuthContext.Provider>,
  );
}

async function openMenu() {
  const user = userEvent.setup();
  const button = screen.getByRole("button", { name: accountMenuLabel });
  await user.click(button);
  const menu = screen.getByRole("navigation", { name: accountMenuLabel });
  return { user, button, menu };
}

beforeEach(() => {
  nav.pathname = "/";
  stubNotificationsApi();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("SiteHeader", () => {
  it("links to sign-in and sign-up when signed out", () => {
    renderHeader(signedOutAuth);
    expect(screen.getByRole("link", { name: signInLabel })).toHaveAttribute("href", "/login");
    expect(screen.getByRole("link", { name: signUpLabel })).toHaveAttribute("href", "/signup");
    expect(screen.queryByRole("navigation", { name: mainNavLabel })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: accountMenuLabel })).not.toBeInTheDocument();
  });

  it("says that the account is loading", () => {
    renderHeader({ ...signedOutAuth, ready: false });
    expect(screen.getByText(authLoadingLabel)).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: signInLabel })).not.toBeInTheDocument();
  });

  it("offers a retry when there is no connection", async () => {
    const refresh = vi.fn(async () => {});
    renderHeader({ ...signedOutAuth, ready: false, connectionFailed: true, refresh });
    expect(screen.getByText(headerNotConnected)).toBeInTheDocument();
    expect(screen.queryByRole("navigation")).not.toBeInTheDocument();
    await userEvent.setup().click(screen.getByRole("button", { name: retryLabel }));
    expect(refresh).toHaveBeenCalledTimes(1);
  });

  it.each([
    ["/", homeNavLabel],
    ["/friends", friendsNavLabel],
    ["/u/minh", profileNavLabel],
  ])("marks only the current page on %s", (pathname, label) => {
    nav.pathname = pathname;
    renderHeader(minhAuth);
    const links = within(screen.getByRole("navigation", { name: mainNavLabel })).getAllByRole(
      "link",
    );
    expect(links.map((link) => link.getAttribute("href"))).toEqual(["/", "/friends", "/u/minh"]);
    expect(
      links.filter((link) => link.hasAttribute("aria-current")).map((link) => link.textContent),
    ).toEqual([label]);
  });

  it("marks nothing on another person's profile", () => {
    nav.pathname = "/u/lan";
    renderHeader(minhAuth);
    expect(screen.queryByRole("link", { current: "page" })).not.toBeInTheDocument();
  });

  it("leaves out Profile until the username is known", () => {
    renderHeader({ ...minhAuth, profile: null, profileFailed: true });
    expect(screen.getByRole("link", { name: friendsNavLabel })).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: profileNavLabel })).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: accountMenuLabel })).toBeInTheDocument();
  });

  it("only offers signing out to someone without a username", async () => {
    const logout = vi.fn(async () => {});
    const profile = minhAuth.profile && { ...minhAuth.profile, username: null };
    renderHeader({ ...minhAuth, profile, logout });
    expect(screen.queryByRole("navigation")).not.toBeInTheDocument();
    expect(screen.getByText(/Minh/)).toBeInTheDocument();
    await userEvent.setup().click(screen.getByRole("button", { name: signOutLabel }));
    expect(logout).toHaveBeenCalledTimes(1);
  });
});

describe("Notification bell", () => {
  it("is only for people with a username", async () => {
    const { unmount } = renderHeader(minhAuth);
    expect(await screen.findByRole("button", { name: bellName(0) })).toBeInTheDocument();
    unmount();

    renderHeader(signedOutAuth);
    expect(screen.queryByRole("button", { name: bellName(0) })).not.toBeInTheDocument();
  });

  it("is not there without a username", () => {
    const profile = minhAuth.profile && { ...minhAuth.profile, username: null };
    renderHeader({ ...minhAuth, profile });
    expect(screen.queryByRole("button", { name: bellName(0) })).not.toBeInTheDocument();
  });
});

describe("Account menu", () => {
  it("opens and closes with its button", async () => {
    renderHeader(minhAuth);
    const { user, button, menu } = await openMenu();
    expect(button).toHaveAttribute("aria-expanded", "true");
    expect(button).toHaveAttribute("aria-controls", menu.id);
    expect(within(menu).getByRole("link", { name: settingsNavLabel })).toHaveAttribute(
      "href",
      "/settings/profile",
    );
    expect(within(menu).getByRole("link", { name: changePasswordLink })).toHaveAttribute(
      "href",
      "/change-password",
    );
    await user.click(button);
    expect(button).toHaveAttribute("aria-expanded", "false");
    expect(menu).not.toBeInTheDocument();
  });

  it("works by keyboard, and Escape returns focus to the button", async () => {
    renderHeader(minhAuth);
    const user = userEvent.setup();
    const button = screen.getByRole("button", { name: accountMenuLabel });
    button.focus();
    await user.keyboard("{Enter}");
    await user.tab();
    expect(screen.getByRole("link", { name: settingsNavLabel })).toHaveFocus();
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("link", { name: settingsNavLabel })).not.toBeInTheDocument();
    expect(button).toHaveFocus();
  });

  it("closes after choosing a link", async () => {
    renderHeader(minhAuth);
    const { user, menu } = await openMenu();
    const link = within(menu).getByRole("link", { name: settingsNavLabel });
    // jsdom cannot navigate.
    link.addEventListener("click", (e) => {
      e.preventDefault();
    });
    await user.click(link);
    expect(menu).not.toBeInTheDocument();
  });

  it("closes when the user clicks elsewhere or tabs past it", async () => {
    renderHeader(minhAuth);
    const { user, button, menu } = await openMenu();
    await user.click(document.body);
    expect(menu).not.toBeInTheDocument();

    await user.click(button);
    screen.getByRole("link", { name: settingsNavLabel }).focus();
    await user.tab({ shift: true });
    expect(button).toHaveAttribute("aria-expanded", "true");
    await user.tab({ shift: true });
    expect(button).toHaveAttribute("aria-expanded", "false");
  });

  it("signs out once, however often it is pressed", async () => {
    let finish = () => {};
    const logout = vi.fn(
      () =>
        new Promise<void>((resolve) => {
          finish = resolve;
        }),
    );
    renderHeader({ ...minhAuth, logout });
    const { user, menu } = await openMenu();
    const signOut = within(menu).getByRole("button", { name: signOutLabel });
    await user.click(signOut);
    await user.click(signOut);
    expect(logout).toHaveBeenCalledTimes(1);
    expect(signOut).toHaveAttribute("aria-disabled", "true");
    finish();
    await vi.waitFor(() => {
      expect(menu).not.toBeInTheDocument();
    });
  });

  it("says when signing out failed", async () => {
    renderHeader({
      ...minhAuth,
      logout: async () => {
        throw new Error("offline");
      },
    });
    const { user, button, menu } = await openMenu();
    await user.click(within(menu).getByRole("button", { name: signOutLabel }));
    expect(await screen.findByRole("alert")).toHaveTextContent(signOutFailed);
    expect(menu).not.toBeInTheDocument();
    expect(button).toHaveFocus();
  });
});

"use client";

import Link from "next/link";
import { useState } from "react";

import {
  accountMenuLabel,
  authLoadingLabel,
  headerNotConnected,
  productName,
  signedInPrefix,
  signInLabel,
  signOutFailed,
  signOutLabel,
  signUpLabel,
} from "@/lib/copy";
import {
  compactClass,
  errorTextClass,
  pageWidthClass,
  primaryButtonClass,
  quietButtonClass,
} from "@/lib/styles";

import { AccountMenu } from "./AccountMenu";
import { useAuth } from "./AuthProvider";
import { Logo } from "./Logo";
import { MainNav } from "./MainNav";
import { RetryButton } from "./RetryButton";

export function SiteHeader() {
  const { user, profile, ready, connectionFailed, logout } = useAuth();
  const [signingOut, setSigningOut] = useState(false);
  const [signOutError, setSignOutError] = useState(false);

  async function onSignOut() {
    setSigningOut(true);
    setSignOutError(false);
    try {
      await logout();
    } catch {
      setSignOutError(true);
    } finally {
      setSigningOut(false);
    }
  }

  // Every other page sends them back to choosing a username.
  const needsUsername = profile !== null && profile.username === null;

  return (
    <header className="relative z-10 border-b border-border bg-inset">
      <div
        className={`${pageWidthClass} flex min-h-19 flex-wrap items-center justify-between gap-2 py-3`}
      >
        <Link
          href="/"
          className="flex items-center gap-1.5 font-heading text-[22px] leading-8 font-extrabold md:gap-2.5 md:text-2xl tracking-[-0.02em] text-foreground"
        >
          <Logo />
          {productName}
        </Link>
        {connectionFailed ? (
          <nav aria-label={accountMenuLabel} className="flex items-center gap-4">
            <span className="text-[15px] text-muted">{headerNotConnected}</span>
            <RetryButton className={quietButtonClass} />
          </nav>
        ) : !ready ? (
          <span className="text-[15px] text-muted">{authLoadingLabel}</span>
        ) : !user ? (
          <nav aria-label={accountMenuLabel} className="flex items-center gap-2">
            <Link href="/login" className={`${quietButtonClass} ${compactClass}`}>
              {signInLabel}
            </Link>
            <Link href="/signup" className={`${primaryButtonClass} ${compactClass}`}>
              {signUpLabel}
            </Link>
          </nav>
        ) : needsUsername ? (
          <nav aria-label={accountMenuLabel} className="flex flex-wrap items-center gap-x-4 gap-y-2">
            <span className="text-[15px] wrap-anywhere text-muted">
              {signedInPrefix} {user.displayName}
            </span>
            <button
              type="button"
              disabled={signingOut}
              onClick={() => {
                void onSignOut();
              }}
              className={quietButtonClass}
            >
              {signOutLabel}
            </button>
          </nav>
        ) : (
          <>
            <MainNav username={profile?.username ?? null} />
            <AccountMenu
              user={user}
              avatarUrl={profile?.avatarUrl ?? null}
              signingOut={signingOut}
              onSignOut={onSignOut}
            />
          </>
        )}
      </div>
      {user && signOutError ? (
        <p role="alert" className={`${errorTextClass} ${pageWidthClass} pb-4`}>
          {signOutFailed}
        </p>
      ) : null}
    </header>
  );
}

"use client";

import Link from "next/link";
import { useState } from "react";

import {
  authLoadingLabel,
  changePasswordLink,
  headerNotConnected,
  productName,
  profileNavLabel,
  settingsNavLabel,
  signInLabel,
  signOutFailed,
  signOutLabel,
  signUpLabel,
  friendsNavLabel,
  signedInPrefix,
} from "@/lib/copy";
import { errorTextClass, linkClass } from "@/lib/styles";

import { useAuth } from "./AuthProvider";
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

  return (
    <header className="border-b border-border">
      <div className="mx-auto flex max-w-xl items-center justify-between gap-4 px-6 py-4">
        <Link
          href="/"
          className="text-sm font-semibold text-foreground"
        >
          {productName}
        </Link>
        <nav aria-label="Account" className="flex items-center gap-4 text-sm">
          {connectionFailed ? (
            <>
              <span className="text-subtle">{headerNotConnected}</span>
              <RetryButton className={linkClass} />
            </>
          ) : !ready ? (
            <span className="text-subtle">{authLoadingLabel}</span>
          ) : user ? (
            <>
              <span className="text-muted">
                {signedInPrefix} {user.displayName}
              </span>
              {profile?.username ? (
                <>
                  <Link href={`/u/${profile.username}`} className={linkClass}>
                    {profileNavLabel}
                  </Link>
                  <Link href="/friends" className={linkClass}>
                    {friendsNavLabel}
                  </Link>
                  <Link href="/settings/profile" className={linkClass}>
                    {settingsNavLabel}
                  </Link>
                </>
              ) : null}
              <Link href="/change-password" className={linkClass}>
                {changePasswordLink}
              </Link>
              <button
                type="button"
                disabled={signingOut}
                onClick={() => {
                  void onSignOut();
                }}
                className={linkClass}
              >
                {signOutLabel}
              </button>
            </>
          ) : (
            <>
              <Link href="/login" className={linkClass}>
                {signInLabel}
              </Link>
              <Link href="/signup" className={linkClass}>
                {signUpLabel}
              </Link>
            </>
          )}
        </nav>
      </div>
      {user && signOutError ? (
        <p role="alert" className={`${errorTextClass} mx-auto max-w-xl px-6 pb-4`}>
          {signOutFailed}
        </p>
      ) : null}
    </header>
  );
}

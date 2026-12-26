"use client";

import Link from "next/link";
import { useEffect, useId, useRef, useState } from "react";

import type { User } from "@/lib/api/client";
import {
  accountMenuLabel,
  changePasswordLink,
  settingsNavLabel,
  signedInPrefix,
  signOutLabel,
} from "@/lib/copy";
import { menuItemClass, menuPanelClass } from "@/lib/styles";

import { Avatar } from "./Avatar";

type AccountMenuProps = {
  user: User;
  avatarUrl: string | null;
  signingOut: boolean;
  /** Resolves when signing out has worked or failed. */
  onSignOut: () => Promise<void>;
};

/**
 * Settings, Change password and Sign out, under the user's avatar. It is a list
 * of links and a button, so Tab moves through it and arrow keys do nothing.
 */
export function AccountMenu({ user, avatarUrl, signingOut, onSignOut }: AccountMenuProps) {
  const id = useId();
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const toggle = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!open) {
      return;
    }
    function onPointerDown(e: PointerEvent) {
      if (e.target instanceof Node && !root.current?.contains(e.target)) {
        setOpen(false);
      }
    }
    document.addEventListener("pointerdown", onPointerDown);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
    };
  }, [open]);

  function closeAndRefocus() {
    setOpen(false);
    toggle.current?.focus();
  }

  return (
    <div
      ref={root}
      className="relative"
      onKeyDown={(e) => {
        if (e.key === "Escape" && open) {
          e.stopPropagation();
          closeAndRefocus();
        }
      }}
      onBlur={(e) => {
        // Tab has moved past the menu. Safari has no relatedTarget for a click.
        if (e.relatedTarget && !e.currentTarget.contains(e.relatedTarget)) {
          setOpen(false);
        }
      }}
    >
      <button
        ref={toggle}
        type="button"
        aria-label={accountMenuLabel}
        aria-expanded={open}
        aria-controls={open ? id : undefined}
        onClick={() => {
          setOpen((v) => !v);
        }}
        className="flex min-h-11 cursor-pointer items-center gap-0.5 rounded-full md:gap-2 text-foreground"
      >
        <Avatar userId={user.id} displayName={user.displayName} src={avatarUrl} size="xs" />
        <svg
          aria-hidden="true"
          viewBox="0 0 20 20"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.75"
          strokeLinecap="round"
          strokeLinejoin="round"
          className="h-5 w-5 flex-none"
        >
          <path d="m5.5 8 4.5 4.5L14.5 8" />
        </svg>
      </button>
      {open ? (
        <nav
          id={id}
          aria-label={accountMenuLabel}
          className={`${menuPanelClass} absolute top-13 right-0 z-20 w-56`}
        >
          <p className="px-3 pt-2 pb-2.5 text-sm wrap-anywhere text-subtle">
            {signedInPrefix} {user.displayName}
          </p>
          <Link href="/settings/profile" onClick={closeAndRefocus} className={menuItemClass}>
            {settingsNavLabel}
          </Link>
          <Link href="/change-password" onClick={closeAndRefocus} className={menuItemClass}>
            {changePasswordLink}
          </Link>
          <button
            type="button"
            // Not disabled, so it keeps the keyboard focus while it works.
            aria-disabled={signingOut}
            onClick={() => {
              if (!signingOut) {
                void onSignOut().then(closeAndRefocus);
              }
            }}
            className={menuItemClass}
          >
            {signOutLabel}
          </button>
        </nav>
      ) : null}
    </div>
  );
}

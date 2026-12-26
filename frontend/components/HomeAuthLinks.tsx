"use client";

import Link from "next/link";

import { signInLabel, signUpLabel } from "@/lib/copy";
import { onAccentOutlineLinkClass, onAccentPrimaryLinkClass } from "@/lib/styles";

import { useAuth } from "./AuthProvider";

export function HomeAuthLinks() {
  const { user, ready } = useAuth();

  // The empty space keeps the page from jumping when the links appear.
  return (
    <div className="flex min-h-13 flex-wrap gap-3">
      {ready && !user ? (
        <>
          <Link href="/signup" className={onAccentPrimaryLinkClass}>
            {signUpLabel}
          </Link>
          <Link href="/login" className={onAccentOutlineLinkClass}>
            {signInLabel}
          </Link>
        </>
      ) : null}
    </div>
  );
}

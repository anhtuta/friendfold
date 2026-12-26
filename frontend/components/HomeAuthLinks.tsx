"use client";

import Link from "next/link";

import { signInLabel, signUpLabel } from "@/lib/copy";

import { useAuth } from "./AuthProvider";

export function HomeAuthLinks() {
  const { user, ready } = useAuth();

  if (!ready || user) {
    return null;
  }

  return (
    <p className="flex gap-4 text-sm">
      <Link
        href="/login"
        className="text-link underline underline-offset-2 hover:text-foreground focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus"
      >
        {signInLabel}
      </Link>
      <Link
        href="/signup"
        className="text-link underline underline-offset-2 hover:text-foreground focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus"
      >
        {signUpLabel}
      </Link>
    </p>
  );
}

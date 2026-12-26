"use client";

import Link from "next/link";

import { signInLabel, signUpLabel } from "@/lib/copy";
import { linkClass } from "@/lib/styles";

import { useAuth } from "./AuthProvider";

export function HomeAuthLinks() {
  const { user, ready } = useAuth();

  if (!ready || user) {
    return null;
  }

  return (
    <p className="flex gap-4 text-sm">
      <Link href="/login" className={linkClass}>
        {signInLabel}
      </Link>
      <Link href="/signup" className={linkClass}>
        {signUpLabel}
      </Link>
    </p>
  );
}

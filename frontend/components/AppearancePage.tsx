"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";

import { appearanceHeading } from "@/lib/copy";
import { columnWidthClass } from "@/lib/styles";

import { AuthPending } from "./AuthPending";
import { useAuth } from "./AuthProvider";
import { SettingsLayout } from "./SettingsLayout";
import { ThemePicker } from "./ThemePicker";

export function AppearancePage() {
  const router = useRouter();
  const { user, ready } = useAuth();

  useEffect(() => {
    if (ready && !user) {
      router.replace("/login");
    }
  }, [ready, user, router]);

  if (!ready || !user) {
    return (
      <main className={`${columnWidthClass} flex grow flex-col justify-center py-16`}>
        <AuthPending />
      </main>
    );
  }

  return (
    <SettingsLayout current="/settings/appearance" heading={appearanceHeading}>
      <ThemePicker />
    </SettingsLayout>
  );
}

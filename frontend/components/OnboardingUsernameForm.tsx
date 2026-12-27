"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

import { patchMyProfile } from "@/lib/api/client";
import {
  genericAuthError,
  onboardingUsernameBody,
  onboardingUsernameHeading,
  onboardingUsernameSubmit,
  usernameHint,
  usernameLabel,
} from "@/lib/copy";
import { fieldClass, labelClass, submitButtonClass } from "@/lib/styles";

import { AccountLayout } from "./AccountLayout";
import { AuthPending } from "./AuthPending";
import { useAuth } from "./AuthProvider";
import { Note } from "./Note";

export function OnboardingUsernameForm() {
  const router = useRouter();
  const { user, profile, ready, refresh } = useAuth();
  const [username, setUsername] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(false);

  useEffect(() => {
    if (ready && !user) {
      router.replace("/login");
    }
  }, [ready, user, router]);

  useEffect(() => {
    if (ready && user && profile?.username) {
      router.replace("/");
    }
  }, [ready, user, profile, router]);

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError(null);
    setPending(true);
    try {
      await patchMyProfile({ username });
      await refresh();
      router.replace("/");
    } catch (err) {
      setError(err instanceof Error ? err.message : genericAuthError);
    } finally {
      setPending(false);
    }
  }

  if (!ready || !user) {
    return (
      <main className="mx-auto flex w-full max-w-xl flex-1 flex-col justify-center gap-4 px-6 py-16">
        <AuthPending />
      </main>
    );
  }

  return (
    <AccountLayout heading={onboardingUsernameHeading}>
      <p className="text-lg leading-7 text-muted">{onboardingUsernameBody}</p>
      <form onSubmit={onSubmit} className="flex flex-col gap-5" noValidate>
        {error ? (
          <Note kind="error">{error}</Note>
        ) : null}
        <div>
          <label className={labelClass}>
            {usernameLabel}
            <input
              className={`${fieldClass} mt-2`}
              name="username"
              autoComplete="username"
              required
              minLength={3}
              maxLength={20}
              pattern="[A-Za-z0-9_]+"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
            />
          </label>
          <p className="mt-2 text-sm text-subtle">{usernameHint}</p>
        </div>
        <button
          type="submit"
          disabled={pending}
          className={`${submitButtonClass} mt-1`}
        >
          {onboardingUsernameSubmit}
        </button>
      </form>
    </AccountLayout>
  );
}

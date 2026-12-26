"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

import { apiFetch, readErrorMessage } from "@/lib/api/client";
import {
  changePasswordHeading,
  changePasswordSubmit,
  changePasswordSuccess,
  confirmPasswordLabel,
  currentPasswordLabel,
  genericAuthError,
  newPasswordLabel,
  passwordMismatch,
} from "@/lib/copy";
import { fieldClass, labelClass, submitButtonClass } from "@/lib/styles";

import { AuthPending } from "./AuthPending";
import { useAuth } from "./AuthProvider";
import { Note } from "./Note";

export function ChangePasswordForm() {
  const router = useRouter();
  const { user, ready, refresh } = useAuth();
  const [currentPassword, setCurrentPassword] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(false);
  const [done, setDone] = useState(false);

  useEffect(() => {
    if (ready && !user) {
      router.replace("/login");
    }
  }, [ready, user, router]);

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (password !== confirm) {
      setError(passwordMismatch);
      return;
    }
    setError(null);
    setPending(true);
    try {
      const res = await apiFetch("/v1/auth/password/change", {
        method: "POST",
        body: JSON.stringify({
          currentPassword,
          newPassword: password,
        }),
      });
      if (res.status === 204) {
        setDone(true);
        await refresh();
        return;
      }
      setError(await readErrorMessage(res));
    } catch {
      setError(genericAuthError);
    } finally {
      setPending(false);
    }
  }

  if (!ready || !user) {
    return (
      <main className="mx-auto flex min-h-[calc(100vh-4rem)] max-w-xl flex-col justify-center gap-4 px-6 py-16">
        <AuthPending />
      </main>
    );
  }

  return (
    <main className="mx-auto flex min-h-[calc(100vh-4rem)] max-w-xl flex-col justify-center gap-6 px-6 py-16">
      <h1 className="text-3xl font-semibold tracking-tight text-foreground">
        {changePasswordHeading}
      </h1>
      {done ? (
        <Note kind="success">{changePasswordSuccess}</Note>
      ) : (
        <form onSubmit={onSubmit} className="flex flex-col gap-4" noValidate>
          {error ? (
            <Note kind="error">{error}</Note>
          ) : null}
          <label className={labelClass}>
            {currentPasswordLabel}
            <input
              className={`${fieldClass} mt-2`}
              type="password"
              name="currentPassword"
              autoComplete="current-password"
              required
              minLength={1}
              maxLength={72}
              value={currentPassword}
              onChange={(e) => setCurrentPassword(e.target.value)}
            />
          </label>
          <label className={labelClass}>
            {newPasswordLabel}
            <input
              className={`${fieldClass} mt-2`}
              type="password"
              name="newPassword"
              autoComplete="new-password"
              required
              minLength={8}
              maxLength={72}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </label>
          <label className={labelClass}>
            {confirmPasswordLabel}
            <input
              className={`${fieldClass} mt-2`}
              type="password"
              name="confirmPassword"
              aria-invalid={error === passwordMismatch || undefined}
              autoComplete="new-password"
              required
              minLength={8}
              maxLength={72}
              value={confirm}
              onChange={(e) => setConfirm(e.target.value)}
            />
          </label>
          <button
            type="submit"
            disabled={pending}
            className={`${submitButtonClass} mt-1`}
          >
            {changePasswordSubmit}
          </button>
        </form>
      )}
    </main>
  );
}

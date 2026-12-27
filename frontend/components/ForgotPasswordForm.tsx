"use client";

import Link from "next/link";
import { useState } from "react";

import { apiFetch, readErrorMessage } from "@/lib/api/client";
import {
  emailLabel,
  forgotPasswordHeading,
  forgotPasswordSent,
  forgotPasswordSubmit,
  genericAuthError,
  signInLabel,
} from "@/lib/copy";
import { fieldClass, labelClass, linkClass, submitButtonClass } from "@/lib/styles";
import { Note } from "./Note";

export function ForgotPasswordForm() {
  const [email, setEmail] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [sent, setSent] = useState(false);
  const [pending, setPending] = useState(false);

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError(null);
    setPending(true);
    try {
      const res = await apiFetch("/v1/auth/password/forgot", {
        method: "POST",
        body: JSON.stringify({ email }),
      });
      if (res.status === 202) {
        setSent(true);
        return;
      }
      setError(await readErrorMessage(res));
    } catch {
      setError(genericAuthError);
    } finally {
      setPending(false);
    }
  }

  return (
    <main className="mx-auto flex min-h-[calc(100vh-4rem)] max-w-xl flex-col justify-center gap-6 px-6 py-16">
      <h1 className="text-3xl font-semibold tracking-tight text-foreground">
        {forgotPasswordHeading}
      </h1>
      {sent ? (
        <Note kind="success">{forgotPasswordSent}</Note>
      ) : (
        <form onSubmit={onSubmit} className="flex flex-col gap-4" noValidate>
          {error ? (
            <Note kind="error">{error}</Note>
          ) : null}
          <label className={labelClass}>
            {emailLabel}
            <input
              className={`${fieldClass} mt-2`}
              type="email"
              name="email"
              autoComplete="email"
              required
              maxLength={254}
              value={email}
              onChange={(e) => setEmail(e.target.value)}
            />
          </label>
          <button
            type="submit"
            disabled={pending}
            className={`${submitButtonClass} mt-1`}
          >
            {forgotPasswordSubmit}
          </button>
        </form>
      )}
      <p className="text-sm text-subtle">
        <Link href="/login" className={linkClass}>
          {signInLabel}
        </Link>
      </p>
    </main>
  );
}

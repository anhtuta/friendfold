"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";

import { apiFetch, readErrorMessage } from "@/lib/api/client";
import {
  emailLabel,
  forgotPasswordLink,
  genericAuthError,
  needAccountPrompt,
  loginHeading,
  passwordLabel,
  signUpLabel,
  submitSignIn,
} from "@/lib/copy";
import { fieldClass, labelClass, linkClass, submitButtonClass } from "@/lib/styles";

import { useAuth } from "./AuthProvider";
import { Note } from "./Note";

export function LoginForm() {
  const router = useRouter();
  const { refresh } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(false);

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError(null);
    setPending(true);
    try {
      const res = await apiFetch("/v1/auth/login", {
        method: "POST",
        body: JSON.stringify({ email, password }),
      });
      if (!res.ok) {
        setError(await readErrorMessage(res));
        return;
      }
      await refresh();
      router.push("/");
    } catch {
      setError(genericAuthError);
    } finally {
      setPending(false);
    }
  }

  return (
    <main className="mx-auto flex min-h-[calc(100vh-4rem)] max-w-xl flex-col justify-center gap-6 px-6 py-16">
      <h1 className="text-3xl font-semibold tracking-tight text-foreground">
        {loginHeading}
      </h1>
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
        <label className={labelClass}>
          {passwordLabel}
          <input
            className={`${fieldClass} mt-2`}
            type="password"
            name="password"
            autoComplete="current-password"
            required
            minLength={1}
            maxLength={72}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        </label>
        <p className="text-sm">
          <Link href="/forgot-password" className={linkClass}>
            {forgotPasswordLink}
          </Link>
        </p>
        <button
          type="submit"
          disabled={pending}
          className={`${submitButtonClass} mt-1`}
        >
          {submitSignIn}
        </button>
      </form>
      <p className="text-sm text-subtle">
        {needAccountPrompt}{" "}
        <Link href="/signup" className={linkClass}>
          {signUpLabel}
        </Link>
      </p>
    </main>
  );
}

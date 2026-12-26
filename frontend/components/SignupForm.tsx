"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";

import { apiFetch, readErrorMessage } from "@/lib/api/client";
import {
  dateOfBirthLabel,
  displayNameLabel,
  emailLabel,
  genericAuthError,
  haveAccountPrompt,
  passwordLabel,
  signInLabel,
  signupHeading,
  submitSignUp,
  termsLabel,
} from "@/lib/copy";
import { fieldClass, labelClass, linkClass, submitButtonClass } from "@/lib/styles";

import { useAuth } from "./AuthProvider";
import { Note } from "./Note";

export function SignupForm() {
  const router = useRouter();
  const { refresh } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [dateOfBirth, setDateOfBirth] = useState("");
  const [termsAccepted, setTermsAccepted] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(false);

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError(null);
    if (!termsAccepted) {
      setError("Terms of use and privacy policy must be accepted");
      return;
    }
    if (password.length < 8) {
      setError("password must be 8–72 bytes");
      return;
    }
    setPending(true);
    try {
      const res = await apiFetch("/v1/auth/register", {
        method: "POST",
        body: JSON.stringify({
          email,
          password,
          displayName,
          dateOfBirth,
          termsAccepted: true,
        }),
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
        {signupHeading}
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
            autoComplete="new-password"
            required
            minLength={8}
            maxLength={72}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        </label>
        <label className={labelClass}>
          {displayNameLabel}
          <input
            className={`${fieldClass} mt-2`}
            type="text"
            name="displayName"
            autoComplete="name"
            required
            minLength={1}
            maxLength={80}
            value={displayName}
            onChange={(e) => setDisplayName(e.target.value)}
          />
        </label>
        <label className={labelClass}>
          {dateOfBirthLabel}
          <input
            className={`${fieldClass} mt-2`}
            type="date"
            name="dateOfBirth"
            required
            value={dateOfBirth}
            onChange={(e) => setDateOfBirth(e.target.value)}
          />
        </label>
        <label className="flex items-start gap-2 text-sm text-muted">
          <input
            className="mt-1"
            type="checkbox"
            name="termsAccepted"
            checked={termsAccepted}
            onChange={(e) => setTermsAccepted(e.target.checked)}
          />
          <span>{termsLabel}</span>
        </label>
        <button
          type="submit"
          disabled={pending}
          className={`${submitButtonClass} mt-1`}
        >
          {submitSignUp}
        </button>
      </form>
      <p className="text-sm text-subtle">
        {haveAccountPrompt}{" "}
        <Link href="/login" className={linkClass}>
          {signInLabel}
        </Link>
      </p>
    </main>
  );
}

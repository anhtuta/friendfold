"use client";

import { usePathname } from "next/navigation";
import { useState } from "react";

import { apiFetch, readErrorMessage } from "@/lib/api/client";
import {
  genericAuthError,
  resendVerificationLabel,
  resendVerificationSent,
  unverifiedBannerMessage,
} from "@/lib/copy";
import { accentGroundClass, onAccentButtonClass, pageWidthClass } from "@/lib/styles";

import { useAuth } from "./AuthProvider";

export function UnverifiedEmailBanner() {
  const { user, ready } = useAuth();
  const pathname = usePathname();
  const [pending, setPending] = useState(false);
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  if (!ready || !user || user.emailVerified || pathname === "/verify-email") {
    return null;
  }

  async function onResend() {
    setPending(true);
    setError(null);
    setMessage(null);
    try {
      const res = await apiFetch("/v1/auth/resend-verification", {
        method: "POST",
      });
      if (!res.ok) {
        setError(await readErrorMessage(res));
        return;
      }
      setMessage(resendVerificationSent);
    } catch {
      setError(genericAuthError);
    } finally {
      setPending(false);
    }
  }

  return (
    <div className={accentGroundClass}>
      <div
        className={`${pageWidthClass} flex flex-wrap items-center justify-between gap-x-6 gap-y-2 py-3`}
      >
        <p className="flex items-center gap-2.5 leading-6 font-semibold">
          <svg
            aria-hidden="true"
            viewBox="0 0 20 20"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.75"
            strokeLinecap="round"
            strokeLinejoin="round"
            className="h-5.5 w-5.5 flex-none"
          >
            <rect x="2.5" y="4" width="15" height="12" rx="2.2" />
            <path d="m3.2 5.6 6.8 5.2 6.8-5.2" />
          </svg>
          {unverifiedBannerMessage}
        </p>
        <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
          {message ? (
            <p role="status" className="text-sm font-medium">
              {message}
            </p>
          ) : null}
          {error ? (
            <p role="alert" className="text-sm font-semibold">
              {error}
            </p>
          ) : null}
          <button
            type="button"
            onClick={() => {
              void onResend();
            }}
            disabled={pending}
            className={onAccentButtonClass}
          >
            {resendVerificationLabel}
          </button>
        </div>
      </div>
    </div>
  );
}

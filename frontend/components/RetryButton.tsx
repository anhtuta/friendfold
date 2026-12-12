"use client";

import { useState } from "react";

import { retryLabel } from "@/lib/copy";

import { useAuth } from "./AuthProvider";

export function RetryButton({ className }: { className: string }) {
  const { refresh } = useAuth();
  const [pending, setPending] = useState(false);

  async function onRetry() {
    setPending(true);
    await refresh();
    setPending(false);
  }

  return (
    <button
      type="button"
      disabled={pending}
      onClick={() => {
        void onRetry();
      }}
      className={className}
    >
      {retryLabel}
    </button>
  );
}

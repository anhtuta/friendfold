"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

import { fetchBlocks, unblockUser, type BlockedUser } from "@/lib/api/client";
import {
  authLoadingLabel,
  blocksEmpty,
  blocksHeading,
  genericAuthError,
  loadMoreLabel,
  unblockLabel,
} from "@/lib/copy";

import { useAuth } from "./AuthProvider";
import { Avatar } from "./Avatar";

const secondaryClass =
  "rounded-md border border-border bg-surface px-3 py-1.5 text-sm font-medium text-foreground hover:bg-background focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:opacity-60";

export function BlocksPage() {
  const router = useRouter();
  const { user, ready } = useAuth();
  const [items, setItems] = useState<BlockedUser[]>([]);
  const [cursor, setCursor] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(false);

  useEffect(() => {
    if (ready && !user) {
      router.replace("/login");
    }
  }, [ready, user, router]);

  const load = useCallback(async (nextCursor?: string) => {
    const page = await fetchBlocks(nextCursor);
    setItems((prev) => (nextCursor ? [...prev, ...page.items] : page.items));
    setCursor(page.nextCursor);
  }, []);

  useEffect(() => {
    if (!ready || !user) {
      return;
    }
    let cancelled = false;
    (async () => {
      try {
        const page = await fetchBlocks();
        if (cancelled) {
          return;
        }
        setItems(page.items);
        setCursor(page.nextCursor);
      } catch (err) {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : genericAuthError);
        }
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [ready, user]);

  async function run(action: () => Promise<unknown>) {
    setError(null);
    setPending(true);
    try {
      await action();
    } catch (err) {
      setError(err instanceof Error ? err.message : genericAuthError);
    } finally {
      setPending(false);
    }
  }

  if (!ready || !user) {
    return (
      <main className="mx-auto max-w-xl px-6 py-16">
        <p className="text-sm text-muted">{authLoadingLabel}</p>
      </main>
    );
  }

  return (
    <main className="mx-auto max-w-xl px-6 py-16">
      <h1 className="text-2xl font-semibold text-foreground">{blocksHeading}</h1>
      {error ? (
        <p role="alert" className="mt-4 text-sm text-danger">
          {error}
        </p>
      ) : null}
      {items.length === 0 ? (
        <p className="mt-6 text-sm text-muted">{blocksEmpty}</p>
      ) : (
        <ul className="mt-6 divide-y divide-border">
          {items.map((item) => (
            <li key={item.id} className="flex items-center gap-3 py-3">
              <Avatar displayName={item.displayName} src={item.avatarUrl} size="md" />
              <Link
                href={`/u/${item.username}`}
                className="text-sm font-medium text-foreground underline-offset-2 hover:underline focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
              >
                {item.displayName}
              </Link>
              <button
                type="button"
                className={`${secondaryClass} ml-auto`}
                disabled={pending}
                onClick={() => {
                  void run(async () => {
                    await unblockUser(item.id);
                    setItems((prev) => prev.filter((row) => row.id !== item.id));
                  });
                }}
              >
                {unblockLabel}
              </button>
            </li>
          ))}
        </ul>
      )}
      {cursor ? (
        <button
          type="button"
          className={`${secondaryClass} mt-4`}
          disabled={pending}
          onClick={() => {
            void run(() => load(cursor));
          }}
        >
          {loadMoreLabel}
        </button>
      ) : null}
    </main>
  );
}

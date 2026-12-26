"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

import { fetchBlocks, unblockUser, type BlockedUser } from "@/lib/api/client";
import {
  blocksEmpty,
  blocksHeading,
  genericAuthError,
  loadMoreLabel,
  unblockLabel,
} from "@/lib/copy";
import { columnWidthClass, nameLinkClass, secondaryButtonClass } from "@/lib/styles";

import { AuthPending } from "./AuthPending";
import { useAuth } from "./AuthProvider";
import { Avatar } from "./Avatar";
import { Note } from "./Note";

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
      <main className={`${columnWidthClass} flex grow flex-col justify-center py-16`}>
        <AuthPending />
      </main>
    );
  }

  return (
    <main className={`${columnWidthClass} py-16`}>
      <h1 className="text-2xl font-semibold text-foreground">{blocksHeading}</h1>
      {error ? (
        <Note kind="error" className="mt-4">{error}</Note>
      ) : null}
      {items.length === 0 ? (
        <p className="mt-6 text-sm text-muted">{blocksEmpty}</p>
      ) : (
        <ul className="mt-6 divide-y divide-border">
          {items.map((item) => (
            <li key={item.id} className="flex items-center gap-3 py-3">
              <Avatar userId={item.id} displayName={item.displayName} src={item.avatarUrl} size="md" />
              <Link href={`/u/${item.username}`} className={nameLinkClass}>
                {item.displayName}
              </Link>
              <button
                type="button"
                className={`${secondaryButtonClass} ml-auto`}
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
          className={`${secondaryButtonClass} mt-4`}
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

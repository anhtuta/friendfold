"use client";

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
import {
  cardClass,
  columnWidthClass,
  loadMoreRowClass,
  secondaryButtonClass,
} from "@/lib/styles";

import { AuthPending } from "./AuthPending";
import { useAuth } from "./AuthProvider";
import { Note } from "./Note";
import { PersonRow } from "./PersonRow";
import { SettingsLayout } from "./SettingsLayout";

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
    <SettingsLayout current="/settings/blocks" heading={blocksHeading}>
      {error ? <Note kind="error">{error}</Note> : null}
      {items.length === 0 ? (
        <p className={`${cardClass} px-6 text-muted`}>{blocksEmpty}</p>
      ) : (
        <ul className={`${cardClass} divide-y divide-border px-6 py-2`}>
          {items.map((item) => (
            <PersonRow key={item.id} person={item}>
              <button
                type="button"
                className={secondaryButtonClass}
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
            </PersonRow>
          ))}
        </ul>
      )}
      {cursor ? (
        <div className={loadMoreRowClass(false)}>
          <button
            type="button"
            className={secondaryButtonClass}
            disabled={pending}
            onClick={() => {
              void run(() => load(cursor));
            }}
          >
            {loadMoreLabel}
          </button>
        </div>
      ) : null}
    </SettingsLayout>
  );
}

"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

import {
  acceptFriendRequest,
  cancelFriendRequest,
  declineFriendRequest,
  fetchFriendRequests,
  fetchMyFriends,
  unfriendUser,
  type FriendListItem,
  type FriendRequest,
} from "@/lib/api/client";
import {
  acceptFriendLabel,
  authLoadingLabel,
  cancelRequestLabel,
  declineFriendLabel,
  friendsEmpty,
  friendsHeading,
  friendsTabLabel,
  genericAuthError,
  incomingEmpty,
  incomingTabLabel,
  loadMoreLabel,
  outgoingEmpty,
  outgoingTabLabel,
  unfriendConfirm,
  unfriendKeepLabel,
  unfriendLabel,
} from "@/lib/copy";

import { useAuth } from "./AuthProvider";
import { Avatar } from "./Avatar";

type Tab = "friends" | "incoming" | "outgoing";

const primaryClass =
  "rounded-md bg-accent px-3 py-1.5 text-sm font-medium text-on-accent hover:opacity-90 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:opacity-60";

const secondaryClass =
  "rounded-md border border-border bg-surface px-3 py-1.5 text-sm font-medium text-foreground hover:bg-background focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:opacity-60";

const dangerClass =
  "rounded-md border border-danger px-3 py-1.5 text-sm font-medium text-danger hover:bg-surface focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-danger disabled:opacity-60";

const tabClass = (active: boolean) =>
  `rounded-md px-3 py-1.5 text-sm font-medium focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent ${
    active
      ? "bg-surface text-foreground"
      : "text-muted hover:text-foreground"
  }`;

export function FriendsPage() {
  const router = useRouter();
  const { user, ready } = useAuth();
  const [tab, setTab] = useState<Tab>("friends");
  const [friends, setFriends] = useState<FriendListItem[]>([]);
  const [incoming, setIncoming] = useState<FriendRequest[]>([]);
  const [outgoing, setOutgoing] = useState<FriendRequest[]>([]);
  const [friendsCursor, setFriendsCursor] = useState<string | null>(null);
  const [incomingCursor, setIncomingCursor] = useState<string | null>(null);
  const [outgoingCursor, setOutgoingCursor] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(false);
  const [confirmUnfriendId, setConfirmUnfriendId] = useState<string | null>(null);

  useEffect(() => {
    if (ready && !user) {
      router.replace("/login");
    }
  }, [ready, user, router]);

  const loadFriends = useCallback(async (cursor?: string) => {
    const page = await fetchMyFriends(cursor);
    setFriends((prev) => (cursor ? [...prev, ...page.items] : page.items));
    setFriendsCursor(page.nextCursor);
  }, []);

  const loadIncoming = useCallback(async (cursor?: string) => {
    const page = await fetchFriendRequests("incoming", cursor);
    setIncoming((prev) => (cursor ? [...prev, ...page.items] : page.items));
    setIncomingCursor(page.nextCursor);
  }, []);

  const loadOutgoing = useCallback(async (cursor?: string) => {
    const page = await fetchFriendRequests("outgoing", cursor);
    setOutgoing((prev) => (cursor ? [...prev, ...page.items] : page.items));
    setOutgoingCursor(page.nextCursor);
  }, []);

  useEffect(() => {
    if (!ready || !user) {
      return;
    }
    let cancelled = false;
    (async () => {
      try {
        const [friendPage, inPage, outPage] = await Promise.all([
          fetchMyFriends(),
          fetchFriendRequests("incoming"),
          fetchFriendRequests("outgoing"),
        ]);
        if (cancelled) {
          return;
        }
        setFriends(friendPage.items);
        setFriendsCursor(friendPage.nextCursor);
        setIncoming(inPage.items);
        setIncomingCursor(inPage.nextCursor);
        setOutgoing(outPage.items);
        setOutgoingCursor(outPage.nextCursor);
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
      <h1 className="text-2xl font-semibold text-foreground">{friendsHeading}</h1>
      <div role="tablist" aria-label={friendsHeading} className="mt-6 flex gap-2">
        <button
          type="button"
          role="tab"
          aria-selected={tab === "friends"}
          className={tabClass(tab === "friends")}
          onClick={() => {
            setTab("friends");
          }}
        >
          {friendsTabLabel}
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={tab === "incoming"}
          className={tabClass(tab === "incoming")}
          onClick={() => {
            setTab("incoming");
          }}
        >
          {incomingTabLabel}
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={tab === "outgoing"}
          className={tabClass(tab === "outgoing")}
          onClick={() => {
            setTab("outgoing");
          }}
        >
          {outgoingTabLabel}
        </button>
      </div>
      {error ? (
        <p role="alert" className="mt-4 text-sm text-danger">
          {error}
        </p>
      ) : null}
      {tab === "friends" ? (
        <section role="tabpanel" className="mt-6">
          {friends.length === 0 ? (
            <p className="text-sm text-muted">{friendsEmpty}</p>
          ) : (
            <ul className="divide-y divide-border">
              {friends.map((item) => (
                <li key={item.id} className="flex items-center gap-3 py-3">
                  <Avatar displayName={item.displayName} src={item.avatarUrl} size="md" />
                  <Link
                    href={`/u/${item.username}`}
                    className="text-sm font-medium text-foreground underline-offset-2 hover:underline focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
                  >
                    {item.displayName}
                  </Link>
                  <div className="ml-auto flex flex-wrap items-center justify-end gap-2">
                    {confirmUnfriendId === item.id ? (
                      <>
                        <span className="text-sm text-muted">{unfriendConfirm}</span>
                        <button
                          type="button"
                          className={dangerClass}
                          disabled={pending}
                          onClick={() => {
                            void run(async () => {
                              await unfriendUser(item.id);
                              setFriends((prev) => prev.filter((f) => f.id !== item.id));
                              setConfirmUnfriendId(null);
                            });
                          }}
                        >
                          {unfriendLabel}
                        </button>
                        <button
                          type="button"
                          className={secondaryClass}
                          disabled={pending}
                          onClick={() => {
                            setConfirmUnfriendId(null);
                          }}
                        >
                          {unfriendKeepLabel}
                        </button>
                      </>
                    ) : (
                      <button
                        type="button"
                        className={secondaryClass}
                        disabled={pending}
                        onClick={() => {
                          setConfirmUnfriendId(item.id);
                        }}
                      >
                        {unfriendLabel}
                      </button>
                    )}
                  </div>
                </li>
              ))}
            </ul>
          )}
          {friendsCursor ? (
            <button
              type="button"
              className={`${secondaryClass} mt-4`}
              disabled={pending}
              onClick={() => {
                void run(() => loadFriends(friendsCursor));
              }}
            >
              {loadMoreLabel}
            </button>
          ) : null}
        </section>
      ) : null}
      {tab === "incoming" ? (
        <section role="tabpanel" className="mt-6">
          {incoming.length === 0 ? (
            <p className="text-sm text-muted">{incomingEmpty}</p>
          ) : (
            <ul className="divide-y divide-border">
              {incoming.map((req) => (
                <li key={req.id} className="flex items-center gap-3 py-3">
                  <Avatar
                    displayName={req.from.displayName}
                    src={req.from.avatarUrl}
                    size="md"
                  />
                  <Link
                    href={`/u/${req.from.username}`}
                    className="text-sm font-medium text-foreground underline-offset-2 hover:underline focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
                  >
                    {req.from.displayName}
                  </Link>
                  <div className="ml-auto flex gap-2">
                    <button
                      type="button"
                      className={primaryClass}
                      disabled={pending}
                      onClick={() => {
                        void run(async () => {
                          await acceptFriendRequest(req.id);
                          setIncoming((prev) => prev.filter((r) => r.id !== req.id));
                          await loadFriends();
                          setTab("friends");
                        });
                      }}
                    >
                      {acceptFriendLabel}
                    </button>
                    <button
                      type="button"
                      className={dangerClass}
                      disabled={pending}
                      onClick={() => {
                        void run(async () => {
                          await declineFriendRequest(req.id);
                          setIncoming((prev) => prev.filter((r) => r.id !== req.id));
                        });
                      }}
                    >
                      {declineFriendLabel}
                    </button>
                  </div>
                </li>
              ))}
            </ul>
          )}
          {incomingCursor ? (
            <button
              type="button"
              className={`${secondaryClass} mt-4`}
              disabled={pending}
              onClick={() => {
                void run(() => loadIncoming(incomingCursor));
              }}
            >
              {loadMoreLabel}
            </button>
          ) : null}
        </section>
      ) : null}
      {tab === "outgoing" ? (
        <section role="tabpanel" className="mt-6">
          {outgoing.length === 0 ? (
            <p className="text-sm text-muted">{outgoingEmpty}</p>
          ) : (
            <ul className="divide-y divide-border">
              {outgoing.map((req) => (
                <li key={req.id} className="flex items-center gap-3 py-3">
                  <Avatar
                    displayName={req.to.displayName}
                    src={req.to.avatarUrl}
                    size="md"
                  />
                  <Link
                    href={`/u/${req.to.username}`}
                    className="text-sm font-medium text-foreground underline-offset-2 hover:underline focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
                  >
                    {req.to.displayName}
                  </Link>
                  <button
                    type="button"
                    className={`${secondaryClass} ml-auto`}
                    disabled={pending}
                    onClick={() => {
                      void run(async () => {
                        await cancelFriendRequest(req.id);
                        setOutgoing((prev) => prev.filter((r) => r.id !== req.id));
                      });
                    }}
                  >
                    {cancelRequestLabel}
                  </button>
                </li>
              ))}
            </ul>
          )}
          {outgoingCursor ? (
            <button
              type="button"
              className={`${secondaryClass} mt-4`}
              disabled={pending}
              onClick={() => {
                void run(() => loadOutgoing(outgoingCursor));
              }}
            >
              {loadMoreLabel}
            </button>
          ) : null}
        </section>
      ) : null}
    </main>
  );
}

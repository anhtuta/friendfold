"use client";

import { useRouter, useSearchParams } from "next/navigation";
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
import {
  cardClass,
  columnWidthClass,
  dangerButtonClass,
  dangerConfirmButtonClass,
  loadMoreRowClass,
  largePageHeadingClass,
  primaryButtonClass,
  secondaryButtonClass,
  tabClass,
  tabListClass,
} from "@/lib/styles";

import { AuthPending } from "./AuthPending";
import { useAuth } from "./AuthProvider";
import { Note } from "./Note";
import { useNotifications } from "./NotificationsProvider";
import { PersonRow } from "./PersonRow";

type Tab = "friends" | "incoming" | "outgoing";

/** The tab in `/friends?tab=`. Friends when it is missing or unknown. */
function tabFrom(param: string | null): Tab {
  return param === "incoming" || param === "outgoing" ? param : "friends";
}

/** Changes the URL, and useSearchParams with it, without loading the page again. */
function setTab(tab: Tab) {
  window.history.replaceState(null, "", tab === "friends" ? "/friends" : `/friends?tab=${tab}`);
}

const listClass = `${cardClass} divide-y divide-border px-6 py-2`;
const emptyClass = `${cardClass} px-6 text-muted`;

export function FriendsPage() {
  const router = useRouter();
  const { user, ready } = useAuth();
  // Opening a notification while on this page must show the new request.
  const { openedCount } = useNotifications();
  const tab = tabFrom(useSearchParams().get("tab"));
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
  }, [ready, user, openedCount]);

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
    <main className={`${columnWidthClass} pt-12 pb-16`}>
      <h1 className={largePageHeadingClass}>{friendsHeading}</h1>
      <div role="tablist" aria-label={friendsHeading} className={`${tabListClass} mt-6`}>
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
        <Note kind="error" className="mt-4">{error}</Note>
      ) : null}
      {tab === "friends" ? (
        <section role="tabpanel" className="mt-5">
          {friends.length === 0 ? (
            <p className={emptyClass}>{friendsEmpty}</p>
          ) : (
            <ul className={listClass}>
              {friends.map((item) => (
                <PersonRow key={item.id} person={item} size="large">
                  {confirmUnfriendId === item.id ? (
                    <>
                      <span className="text-[15px] leading-[22px]">{unfriendConfirm}</span>
                      <button
                        type="button"
                        className={dangerConfirmButtonClass}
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
                        className={secondaryButtonClass}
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
                      className={secondaryButtonClass}
                      disabled={pending}
                      onClick={() => {
                        setConfirmUnfriendId(item.id);
                      }}
                    >
                      {unfriendLabel}
                    </button>
                  )}
                </PersonRow>
              ))}
            </ul>
          )}
          {friendsCursor ? (
            <div className={`${loadMoreRowClass(false)} mt-5`}>
              <button
                type="button"
                className={secondaryButtonClass}
                disabled={pending}
                onClick={() => {
                  void run(() => loadFriends(friendsCursor));
                }}
              >
                {loadMoreLabel}
              </button>
            </div>
          ) : null}
        </section>
      ) : null}
      {tab === "incoming" ? (
        <section role="tabpanel" className="mt-5">
          {incoming.length === 0 ? (
            <p className={emptyClass}>{incomingEmpty}</p>
          ) : (
            <ul className={listClass}>
              {incoming.map((req) => (
                <PersonRow key={req.id} person={req.from} size="large">
                  <button
                    type="button"
                    className={primaryButtonClass}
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
                    className={dangerButtonClass}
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
                </PersonRow>
              ))}
            </ul>
          )}
          {incomingCursor ? (
            <div className={`${loadMoreRowClass(false)} mt-5`}>
              <button
                type="button"
                className={secondaryButtonClass}
                disabled={pending}
                onClick={() => {
                  void run(() => loadIncoming(incomingCursor));
                }}
              >
                {loadMoreLabel}
              </button>
            </div>
          ) : null}
        </section>
      ) : null}
      {tab === "outgoing" ? (
        <section role="tabpanel" className="mt-5">
          {outgoing.length === 0 ? (
            <p className={emptyClass}>{outgoingEmpty}</p>
          ) : (
            <ul className={listClass}>
              {outgoing.map((req) => (
                <PersonRow key={req.id} person={req.to} size="large">
                  <button
                    type="button"
                    className={secondaryButtonClass}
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
                </PersonRow>
              ))}
            </ul>
          )}
          {outgoingCursor ? (
            <div className={`${loadMoreRowClass(false)} mt-5`}>
              <button
                type="button"
                className={secondaryButtonClass}
                disabled={pending}
                onClick={() => {
                  void run(() => loadOutgoing(outgoingCursor));
                }}
              >
                {loadMoreLabel}
              </button>
            </div>
          ) : null}
        </section>
      ) : null}
    </main>
  );
}

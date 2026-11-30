"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";

import {
  fetchUserFriends,
  type FriendListItem,
} from "@/lib/api/client";
import {
  friendsHeading,
  genericAuthError,
  loadMoreLabel,
  profileFriendsEmpty,
  profileFriendsHeading,
  profileFriendsSignIn,
  signInLabel,
} from "@/lib/copy";

import { useAuth } from "./AuthProvider";
import { Avatar } from "./Avatar";

const secondaryClass =
  "rounded-md border border-border bg-surface px-3 py-1.5 text-sm font-medium text-foreground hover:bg-background focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:opacity-60";

type ProfileFriendsProps = {
  username: string;
};

export function ProfileFriends({ username }: ProfileFriendsProps) {
  const { user, ready } = useAuth();
  const [items, setItems] = useState<FriendListItem[]>([]);
  const [friendCount, setFriendCount] = useState<number | null>(null);
  const [cursor, setCursor] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(false);

  const load = useCallback(
    async (nextCursor?: string) => {
      const page = await fetchUserFriends(username, nextCursor);
      setItems((prev) => (nextCursor ? [...prev, ...page.items] : page.items));
      setFriendCount(page.friendCount);
      setCursor(page.nextCursor);
    },
    [username],
  );

  useEffect(() => {
    if (!ready || !user) {
      return;
    }
    let cancelled = false;
    (async () => {
      try {
        const page = await fetchUserFriends(username);
        if (cancelled) {
          return;
        }
        setItems(page.items);
        setFriendCount(page.friendCount);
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
  }, [ready, user, username]);

  if (!ready) {
    return null;
  }

  if (!user) {
    return (
      <section id="friends" className="mt-8">
        <p className="text-sm text-muted">
          {profileFriendsSignIn}{" "}
          <Link
            href="/login"
            className="text-accent underline underline-offset-2 hover:text-foreground focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
          >
            {signInLabel}
          </Link>
        </p>
      </section>
    );
  }

  return (
    <section id="friends" className="mt-8">
      <h2 className="text-lg font-semibold text-foreground">
        <a
          href="#friends"
          className="text-foreground underline-offset-2 hover:underline focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
        >
          {friendCount === null ? friendsHeading : profileFriendsHeading(friendCount)}
        </a>
      </h2>
      {error ? (
        <p role="alert" className="mt-2 text-sm text-danger">
          {error}
        </p>
      ) : null}
      {friendCount === 0 ? (
        <p className="mt-3 text-sm text-muted">{profileFriendsEmpty}</p>
      ) : (
        <ul className="mt-3 divide-y divide-border">
          {items.map((item) => (
            <li key={item.id} className="flex items-center gap-3 py-3">
              <Avatar displayName={item.displayName} src={item.avatarUrl} size="md" />
              <Link
                href={`/u/${item.username}`}
                className="text-sm font-medium text-foreground underline-offset-2 hover:underline focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
              >
                {item.displayName}
              </Link>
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
            setPending(true);
            setError(null);
            void load(cursor)
              .catch((err: unknown) => {
                setError(err instanceof Error ? err.message : genericAuthError);
              })
              .finally(() => {
                setPending(false);
              });
          }}
        >
          {loadMoreLabel}
        </button>
      ) : null}
    </section>
  );
}

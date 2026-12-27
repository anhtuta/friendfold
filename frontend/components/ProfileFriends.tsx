"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";

import {
  fetchUserFriends,
  type FriendListItem,
} from "@/lib/api/client";
import {
  friendSignInPrompt,
  friendsHeading,
  genericAuthError,
  loadMoreLabel,
  profileFriendsEmpty,
  profileFriendsHeading,
  profileFriendsSignIn,
  signInLabel,
} from "@/lib/copy";
import {
  cardClass,
  cardHeadingClass,
  headingLinkClass,
  linkClass,
  loadMoreRowClass,
  secondaryButtonClass,
} from "@/lib/styles";

import { useAuth } from "./AuthProvider";
import { ErrorLine } from "./ErrorLine";
import { PersonRow } from "./PersonRow";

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
      <section id="friends" className={`${cardClass} divide-y divide-border text-muted`}>
        {[friendSignInPrompt, profileFriendsSignIn].map((prompt) => (
          <p key={prompt} className="py-3 first:pt-0 last:pb-0">
            {prompt}{" "}
            <Link href="/login" className={linkClass}>
              {signInLabel}
            </Link>
          </p>
        ))}
      </section>
    );
  }

  return (
    <section id="friends" className={cardClass}>
      <h2 className={cardHeadingClass}>
        <a href="#friends" className={headingLinkClass}>
          {friendCount === null ? friendsHeading : profileFriendsHeading(friendCount)}
        </a>
      </h2>
      {friendCount === 0 ? (
        <p className="mt-2 text-muted">{profileFriendsEmpty}</p>
      ) : items.length > 0 ? (
        <ul className="mt-2 -mb-3 divide-y divide-border">
          {items.map((item) => (
            <PersonRow key={item.id} person={item} />
          ))}
        </ul>
      ) : null}
      {error ? (
        <div className="mt-5">
          <ErrorLine message={error} />
        </div>
      ) : null}
      {cursor ? (
        <div className={`${loadMoreRowClass(false)} mt-5`}>
          <button
            type="button"
            className={secondaryButtonClass}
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
        </div>
      ) : null}
    </section>
  );
}

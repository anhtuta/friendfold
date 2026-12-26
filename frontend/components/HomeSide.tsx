"use client";

import Link from "next/link";
import { useEffect, useState } from "react";

import { fetchMyFriends, type FriendList } from "@/lib/api/client";
import { profileFriendsHeading, profileHandlePrefix } from "@/lib/copy";
import { cardClass, cardHeadingClass, headingLinkClass } from "@/lib/styles";

import { useAuth } from "./AuthProvider";
import { Avatar } from "./Avatar";
import { CoverPhoto } from "./CoverPhoto";
import { PersonRow } from "./PersonRow";

const friendsShown = 3;

/**
 * Your profile and up to three friends, beside the feed. It is an extra, so
 * without friends, or when they cannot be loaded, that card is left out.
 */
export function HomeSide() {
  const { profile } = useAuth();
  const [friends, setFriends] = useState<FriendList | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const page = await fetchMyFriends();
        if (!cancelled) {
          setFriends(page);
        }
      } catch {
        // Friends has its own page, which reports errors.
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  if (!profile?.username) {
    return null;
  }
  return (
    <div className="flex flex-col gap-5">
      <div className={`${cardClass} overflow-hidden`}>
        <div className="-mx-5 -mt-5">
          <CoverPhoto
            userId={profile.id}
            displayName={profile.displayName}
            src={profile.coverUrl}
            className="h-22"
          />
        </div>
        <div className="relative -mt-9">
          <Avatar
            userId={profile.id}
            displayName={profile.displayName}
            src={profile.avatarUrl}
            size="card"
          />
        </div>
        <p className="mt-2.5 font-heading text-2xl leading-[30px] font-bold wrap-anywhere">
          <Link href={`/u/${profile.username}`} className={headingLinkClass}>
            {profile.displayName}
          </Link>
        </p>
        <p className="text-[15px] leading-[22px] wrap-anywhere text-subtle">
          {profileHandlePrefix}
          {profile.username}
        </p>
      </div>
      {friends && friends.items.length > 0 ? (
        <section aria-labelledby="home-friends-heading" className={`${cardClass} pb-2`}>
          <h2 id="home-friends-heading" className={cardHeadingClass}>
            <Link href="/friends" className={headingLinkClass}>
              {profileFriendsHeading(friends.friendCount)}
            </Link>
          </h2>
          <ul className="mt-2 divide-y divide-border">
            {friends.items.slice(0, friendsShown).map((friend) => (
              <PersonRow key={friend.id} person={friend} />
            ))}
          </ul>
        </section>
      ) : null}
    </div>
  );
}

"use client";

import { useState } from "react";

import type { Post } from "@/lib/api/client";
import { homeHeading } from "@/lib/copy";
import type { FeedResult } from "@/lib/loadFeed";
import { cardClass, pageWidthClass, sideRightClass } from "@/lib/styles";

import { useAuth } from "./AuthProvider";
import { FeedList } from "./FeedList";
import { HomeSide } from "./HomeSide";
import { PostComposer } from "./PostComposer";

/** Home for a signed-in user: the composer, then the feed. */
export function HomeFeed({ initial }: { initial: FeedResult }) {
  const { user, profile, ready, connectionFailed, profileFailed } = useAuth();
  const [created, setCreated] = useState<Post[]>([]);
  const checking = !connectionFailed && (!ready || (user !== null && !profile && !profileFailed));

  return (
    <main className={`${pageWidthClass} ${sideRightClass} pt-8 pb-16`}>
      <h1 className="sr-only">{homeHeading}</h1>
      <div className="flex min-w-0 flex-col gap-5">
        {profile?.username ? (
          <PostComposer
            onCreated={(post) => {
              setCreated((prev) => [post, ...prev]);
            }}
          />
        ) : checking ? (
          // Holds the composer's place so the posts below do not jump.
          <div aria-hidden="true" className={`${cardClass} h-49`} />
        ) : null}
        <FeedList initial={initial} created={created} />
      </div>
      {/* Hidden on small screens. Below a feed that keeps loading, nobody would reach it. */}
      <div className="hidden min-w-0 min-[940px]:block">
        <HomeSide />
      </div>
    </main>
  );
}

"use client";

import { useState } from "react";

import type { Post } from "@/lib/api/client";
import { homeHeading } from "@/lib/copy";
import type { FeedResult } from "@/lib/loadFeed";
import { cardClass } from "@/lib/styles";

import { useAuth } from "./AuthProvider";
import { FeedList } from "./FeedList";
import { PostComposer } from "./PostComposer";

/** Home for a signed-in user: the composer, then the feed. */
export function HomeFeed({ initial }: { initial: FeedResult }) {
  const { user, profile, ready, connectionFailed, profileFailed } = useAuth();
  const [created, setCreated] = useState<Post[]>([]);
  const checking = !connectionFailed && (!ready || (user !== null && !profile && !profileFailed));

  return (
    <main className="mx-auto flex max-w-xl flex-col gap-4 px-6 py-10">
      <h1 className="sr-only">{homeHeading}</h1>
      {profile?.username ? (
        <PostComposer
          onCreated={(post) => {
            setCreated((prev) => [post, ...prev]);
          }}
        />
      ) : checking ? (
        // Holds the composer's place so the posts below do not jump.
        <div aria-hidden="true" className={`${cardClass} h-48`} />
      ) : null}
      <FeedList initial={initial} created={created} />
    </main>
  );
}

"use client";

import { tagline } from "@/lib/copy";
import type { FeedResult } from "@/lib/loadFeed";
import { accentGroundClass, pageWidthClass } from "@/lib/styles";

import { useAuth } from "./AuthProvider";
import { HomeAuthLinks } from "./HomeAuthLinks";
import { HomeFeed } from "./HomeFeed";
import { PaperDolls } from "./PaperDolls";

/** The feed for a signed-in user, and the welcome page for everyone else. */
export function HomePage({ feed }: { feed: FeedResult }) {
  const { user, ready } = useAuth();
  // Until the browser knows who is signed in, go by what the server saw.
  const signedIn = ready ? user !== null : feed.kind !== "signedOut";

  if (signedIn) {
    const viewerId = feed.kind === "ok" ? feed.viewerId : undefined;
    // A restored page can hold the feed of someone who was signed in before.
    const usable = !user || viewerId === undefined || viewerId === user.id;
    return (
      <HomeFeed
        key={user?.id ?? viewerId}
        initial={usable ? feed : { kind: "signedOut" }}
      />
    );
  }
  return (
    <main
      className={`${accentGroundClass} flex shrink-0 grow flex-col justify-between overflow-hidden`}
    >
      <div className={`${pageWidthClass} flex flex-col items-start gap-9 pt-16 pb-12`}>
        <h1 className="max-w-225 text-[clamp(52px,9.5vw,120px)] leading-[0.94] font-extrabold tracking-[-0.045em] text-balance">
          {tagline}
        </h1>
        <HomeAuthLinks />
      </div>
      <PaperDolls
        dolls={["blue", "coral", "green", "violet", "pink", "teal", "coral", "blue"]}
      />
    </main>
  );
}

"use client";

import { productName, tagline } from "@/lib/copy";
import type { FeedResult } from "@/lib/loadFeed";

import { useAuth } from "./AuthProvider";
import { HomeAuthLinks } from "./HomeAuthLinks";
import { HomeFeed } from "./HomeFeed";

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
    <main className="mx-auto flex min-h-[calc(100vh-4rem)] max-w-xl flex-col justify-center gap-4 px-6 py-16">
      <h1 className="text-4xl font-semibold tracking-tight text-foreground">
        {productName}
      </h1>
      <p className="text-lg text-muted">{tagline}</p>
      <HomeAuthLinks />
    </main>
  );
}

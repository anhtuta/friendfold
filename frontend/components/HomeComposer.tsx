"use client";

import Link from "next/link";
import { useState } from "react";

import type { Post } from "@/lib/api/client";
import { postCreatedMessage, viewPostLabel } from "@/lib/copy";

import { useAuth } from "./AuthProvider";
import { PostComposer } from "./PostComposer";

/**
 * The composer on Home for a signed-in user with a username. There is no feed
 * yet (feature 06), so after posting it links to the new post.
 */
export function HomeComposer() {
  const { user, profile, ready } = useAuth();
  const [created, setCreated] = useState<Post | null>(null);

  if (!ready || !user || !profile?.username) {
    return null;
  }
  return (
    <section className="flex flex-col gap-3">
      <PostComposer onCreated={setCreated} />
      {created ? (
        <p role="status" className="text-sm text-muted">
          {postCreatedMessage}{" "}
          <Link
            href={`/p/${created.id}`}
            className="text-accent underline underline-offset-2 hover:text-foreground focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
          >
            {viewPostLabel}
          </Link>
        </p>
      ) : null}
    </section>
  );
}

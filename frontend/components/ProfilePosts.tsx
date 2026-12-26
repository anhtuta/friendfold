"use client";

import { useCallback, useEffect, useState } from "react";

import { fetchUserPosts, type Post } from "@/lib/api/client";
import {
  genericAuthError,
  loadMoreLabel,
  postsHeading,
  postsLoadError,
  profilePostsEmpty,
  retryLabel,
} from "@/lib/copy";
import {
  cardClass,
  cardHeadingClass,
  loadMoreRowClass,
  primaryButtonClass,
  secondaryButtonClass,
} from "@/lib/styles";

import { useAuth } from "./AuthProvider";
import { ErrorLine } from "./ErrorLine";
import { PostComposer } from "./PostComposer";
import { PostItem } from "./PostItem";

type ProfilePostsProps = {
  username: string;
};

type State =
  | { kind: "loading" }
  | { kind: "error" }
  | { kind: "ready"; items: Post[]; cursor: string | null };

/** The profile timeline: newest first, with "Load more". */
export function ProfilePosts({ username }: ProfilePostsProps) {
  const { profile } = useAuth();
  const isOwner = profile?.username === username.toLowerCase();
  const [state, setState] = useState<State>({ kind: "loading" });
  const [moreError, setMoreError] = useState<string | null>(null);
  const [pending, setPending] = useState(false);
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const page = await fetchUserPosts(username);
        if (!cancelled) {
          setState(
            page
              ? { kind: "ready", items: page.items, cursor: page.nextCursor }
              : { kind: "ready", items: [], cursor: null },
          );
        }
      } catch {
        if (!cancelled) {
          setState({ kind: "error" });
        }
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [username, attempt]);

  const loadMore = useCallback(
    async (cursor: string) => {
      const page = await fetchUserPosts(username, cursor);
      setState((prev) =>
        prev.kind === "ready" && page
          ? { kind: "ready", items: [...prev.items, ...page.items], cursor: page.nextCursor }
          : prev,
      );
    },
    [username],
  );

  return (
    <section aria-labelledby="posts-heading" className="flex min-w-0 flex-col gap-4">
      <h2 id="posts-heading" className={cardHeadingClass}>
        {postsHeading}
      </h2>
      {isOwner ? (
        <PostComposer
          onCreated={(post) => {
            setState((prev) =>
              prev.kind === "ready"
                ? { ...prev, items: [post, ...prev.items] }
                : { kind: "ready", items: [post], cursor: null },
            );
          }}
        />
      ) : null}
      {state.kind === "loading" ? null : state.kind === "error" ? (
        <div className={`${cardClass} ${loadMoreRowClass(true)}`}>
          <ErrorLine message={postsLoadError} />
          <button
            type="button"
            className={primaryButtonClass}
            onClick={() => {
              setState({ kind: "loading" });
              setAttempt((n) => n + 1);
            }}
          >
            {retryLabel}
          </button>
        </div>
      ) : state.items.length === 0 ? (
        <p className={`${cardClass} text-muted`}>{profilePostsEmpty}</p>
      ) : (
        <ul className="flex flex-col gap-4">
          {state.items.map((post) => (
            <li key={post.id}>
              <PostItem
                post={post}
                onDeleted={(deleted) => {
                  setState((prev) =>
                    prev.kind === "ready"
                      ? { ...prev, items: prev.items.filter((p) => p.id !== deleted.id) }
                      : prev,
                  );
                }}
              />
            </li>
          ))}
        </ul>
      )}
      {state.kind === "ready" && state.cursor ? (
        <div className={moreError ? `${cardClass} ${loadMoreRowClass(true)}` : loadMoreRowClass(false)}>
          {moreError ? <ErrorLine message={moreError} /> : null}
          <button
            type="button"
            className={moreError ? primaryButtonClass : secondaryButtonClass}
            disabled={pending}
            onClick={() => {
              const cursor = state.cursor;
              if (!cursor) {
                return;
              }
              setPending(true);
              setMoreError(null);
              void loadMore(cursor)
                .catch((err: unknown) => {
                  setMoreError(err instanceof Error ? err.message : genericAuthError);
                })
                .finally(() => {
                  setPending(false);
                });
            }}
          >
            {moreError ? retryLabel : loadMoreLabel}
          </button>
        </div>
      ) : null}
    </section>
  );
}

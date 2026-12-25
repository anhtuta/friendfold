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

import { useAuth } from "./AuthProvider";
import { PostComposer } from "./PostComposer";
import { PostItem } from "./PostItem";

const secondaryClass =
  "rounded-md border border-border bg-surface px-3 py-1.5 text-sm font-medium text-foreground hover:bg-background focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:opacity-60";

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
    <section aria-labelledby="posts-heading" className="mt-10 border-t border-border pt-6">
      <h2 id="posts-heading" className="text-lg font-semibold text-foreground">
        {postsHeading}
      </h2>
      {isOwner ? (
        <div className="mt-3">
          <PostComposer
            onCreated={(post) => {
              setState((prev) =>
                prev.kind === "ready"
                  ? { ...prev, items: [post, ...prev.items] }
                  : { kind: "ready", items: [post], cursor: null },
              );
            }}
          />
        </div>
      ) : null}
      {state.kind === "loading" ? null : state.kind === "error" ? (
        <div role="alert" className="mt-3 flex items-center gap-3">
          <p className="text-sm text-danger">{postsLoadError}</p>
          <button
            type="button"
            className={secondaryClass}
            onClick={() => {
              setState({ kind: "loading" });
              setAttempt((n) => n + 1);
            }}
          >
            {retryLabel}
          </button>
        </div>
      ) : state.items.length === 0 ? (
        <p className="mt-3 text-sm text-subtle">{profilePostsEmpty}</p>
      ) : (
        <ul className="mt-3 flex flex-col gap-4">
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
      {moreError ? (
        <p role="alert" className="mt-3 text-sm text-danger">
          {moreError}
        </p>
      ) : null}
      {state.kind === "ready" && state.cursor ? (
        <button
          type="button"
          className={`${secondaryClass} mt-4`}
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
          {loadMoreLabel}
        </button>
      ) : null}
    </section>
  );
}

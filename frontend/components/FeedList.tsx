"use client";

import Link from "next/link";
import { useCallback, useEffect, useRef, useState } from "react";

import { ApiError, fetchFeed, type Post } from "@/lib/api/client";
import {
  feedEmpty,
  feedEndLabel,
  feedFindFriendsLabel,
  feedLoadError,
  feedLoadingLabel,
  feedMoreError,
  loadMoreLabel,
  retryLabel,
} from "@/lib/copy";
import type { FeedResult } from "@/lib/loadFeed";
import {
  cardClass,
  loadMoreRowClass,
  primaryButtonClass,
  secondaryButtonClass,
} from "@/lib/styles";

import { useAuth } from "./AuthProvider";
import { ErrorLine } from "./ErrorLine";
import { PaperDolls } from "./PaperDolls";
import { PostItem } from "./PostItem";

/** Start loading this far before the end, so scrolling rarely has to wait. */
const loadAhead = "600px";

type FeedListProps = {
  /** The first page from the server. "signedOut" means load it here instead. */
  initial: FeedResult;
  /** Posts just written on this page, newest first. */
  created: Post[];
};

type State = {
  items: Post[];
  /** undefined until the first page is loaded; null after the last one. */
  cursor: string | null | undefined;
  /** "retrying" is loading after an error; the button stays, with its focus. */
  status: "idle" | "loading" | "retrying" | "error";
  error: string | null;
};

function initialState(initial: FeedResult): State {
  if (initial.kind === "ok") {
    return {
      items: initial.page.items,
      cursor: initial.page.nextCursor,
      status: "idle",
      error: null,
    };
  }
  const failed = initial.kind === "error";
  return {
    items: [],
    cursor: undefined,
    status: failed ? "error" : "loading",
    error: failed ? feedLoadError : null,
  };
}

/** The home feed, newest first. It loads more near the end, or by button. */
export function FeedList({ initial, created }: FeedListProps) {
  const { refresh } = useAuth();
  const [state, setState] = useState(() => initialState(initial));
  const [deleted, setDeleted] = useState<ReadonlySet<string>>(new Set());
  const inFlight = useRef(false);
  const button = useRef<HTMLButtonElement>(null);
  const end = useRef<HTMLParagraphElement>(null);
  const focusEnd = useRef(false);
  const { cursor, status, error } = state;

  const load = useCallback(
    async (from: string | undefined) => {
      if (inFlight.current) {
        return;
      }
      inFlight.current = true;
      setState((prev) => ({
        ...prev,
        status: prev.status === "error" ? "retrying" : "loading",
        error: null,
      }));
      try {
        const page = await fetchFeed(from);
        // The button goes away with the last page. If it has focus, the
        // message that replaces it takes over, or focus would jump to the top.
        focusEnd.current =
          page.nextCursor === null &&
          button.current !== null &&
          document.activeElement === button.current;
        setState((prev) => ({
          items: [...prev.items, ...page.items],
          cursor: page.nextCursor,
          status: "idle",
          error: null,
        }));
      } catch (err) {
        let message = from === undefined ? feedLoadError : feedMoreError;
        if (err instanceof ApiError && err.code === "rate_limited") {
          message = err.message;
        }
        setState((prev) => ({ ...prev, status: "error", error: message }));
        if (err instanceof ApiError && err.status === 401) {
          void refresh(); // The session ended; Home shows the welcome page.
        }
      } finally {
        inFlight.current = false;
      }
    },
    [refresh],
  );

  useEffect(() => {
    if (initial.kind === "signedOut") {
      (async () => {
        await load(undefined);
      })();
    }
  }, [initial.kind, load]);

  // A new observer for each cursor reports at once if the end is still in
  // view, for example after a short page.
  useEffect(() => {
    const target = button.current;
    if (!cursor || status !== "idle" || !target || typeof IntersectionObserver === "undefined") {
      return;
    }
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          void load(cursor);
        }
      },
      { rootMargin: loadAhead },
    );
    observer.observe(target);
    return () => {
      observer.disconnect();
    };
  }, [cursor, status, load]);

  useEffect(() => {
    if (focusEnd.current) {
      focusEnd.current = false;
      end.current?.focus();
    }
  }, [cursor]);

  const seen = new Set(deleted);
  const posts = [...created, ...state.items].filter((post) => {
    if (seen.has(post.id)) {
      return false;
    }
    seen.add(post.id);
    return true;
  });
  const finished = cursor === null;
  const retry = status === "error" || status === "retrying";
  const loading = status === "loading" || status === "retrying";

  return (
    <div className="flex flex-col gap-5">
      {posts.length > 0 ? (
        <ul className="flex flex-col gap-5">
          {posts.map((post) => (
            <li key={post.id}>
              <PostItem
                post={post}
                onDeleted={({ id }) => {
                  setDeleted((prev) => new Set(prev).add(id));
                }}
              />
            </li>
          ))}
        </ul>
      ) : null}
      {finished && posts.length === 0 ? (
        <div className={`${cardClass} flex flex-col items-center gap-5 py-10 text-center`}>
          <div className="w-75 max-w-full">
            <PaperDolls dolls={["blue", "missing", "missing"]} />
          </div>
          <p className="text-lg leading-7">{feedEmpty}</p>
          <Link href="/friends" className={primaryButtonClass}>
            {feedFindFriendsLabel}
          </Link>
        </div>
      ) : null}
      {/* Always present, so screen readers announce what appears in it. */}
      <div role="status" className="text-center font-semibold text-subtle empty:-mb-5">
        {loading ? <p>{feedLoadingLabel}</p> : null}
        {finished && posts.length > 0 ? (
          <p ref={end} tabIndex={-1} className="focus:outline-none">
            {feedEndLabel}
          </p>
        ) : null}
      </div>
      {cursor || retry ? (
        <div className={retry ? `${cardClass} ${loadMoreRowClass(true)}` : loadMoreRowClass(false)}>
          {error ? <ErrorLine message={error} /> : null}
          {/* aria-disabled, because a disabled button would lose keyboard focus. */}
          <button
            ref={button}
            type="button"
            aria-disabled={loading}
            className={retry ? `${primaryButtonClass} ml-auto` : secondaryButtonClass}
            onClick={() => {
              void load(cursor ?? undefined);
            }}
          >
            {retry ? retryLabel : loadMoreLabel}
          </button>
        </div>
      ) : null}
    </div>
  );
}

"use client";

import Link from "next/link";
import { useRef, useState } from "react";

import { ApiError, setPostLiked, type LikeState, type Post } from "@/lib/api/client";
import { likeButtonName, likeError, likeLabel, likesCount, signInToLikeLabel } from "@/lib/copy";

import { useAuth } from "./AuthProvider";

type LikeButtonProps = {
  post: Pick<Post, "id" | "likeCount" | "likedByMe">;
};

/**
 * Likes a post. The button changes at once and one request runs at a time:
 * clicks made meanwhile only change what is wanted, and a follow-up request is
 * sent if the server ended up with something else.
 */
export function LikeButton({ post }: LikeButtonProps) {
  const { user, ready, refresh } = useAuth();
  const [saved, setSaved] = useState<LikeState>({
    likeCount: post.likeCount,
    likedByMe: post.likedByMe,
  });
  const [liked, setLiked] = useState(post.likedByMe);
  const [error, setError] = useState<string | null>(null);
  const wanted = useRef(post.likedByMe);
  const saving = useRef(false);
  const count = saved.likeCount - Number(saved.likedByMe) + Number(liked);

  async function save(from: LikeState) {
    saving.current = true;
    let current = from;
    try {
      while (wanted.current !== current.likedByMe) {
        current = await setPostLiked(post.id, wanted.current);
        setSaved(current);
      }
    } catch (err) {
      wanted.current = current.likedByMe;
      setLiked(current.likedByMe);
      const known = err instanceof ApiError && err.code !== null && err.status < 500;
      setError(known ? err.message : likeError);
      if (err instanceof ApiError && err.status === 401) {
        void refresh(); // The session ended; the sign-in link replaces the button.
      }
    } finally {
      saving.current = false;
    }
  }

  if (ready && !user) {
    return (
      <p className="flex flex-wrap items-center gap-x-2 py-1 text-sm text-subtle">
        {count > 0 ? <span>{likesCount(count)}</span> : null}
        <Link
          href="/login"
          className="text-accent underline underline-offset-2 hover:text-foreground focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
        >
          {signInToLikeLabel}
        </Link>
      </p>
    );
  }

  return (
    <>
      <button
        type="button"
        aria-pressed={liked}
        aria-label={likeButtonName(count)}
        onClick={() => {
          wanted.current = !wanted.current;
          setLiked(wanted.current);
          setError(null);
          if (!saving.current) {
            void save(saved);
          }
        }}
        className={`flex items-center gap-1.5 rounded-md px-2 py-1 text-sm font-medium hover:bg-background focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent ${liked ? "text-accent" : "text-subtle"}`}
      >
        <svg
          aria-hidden="true"
          viewBox="0 0 20 20"
          className={`h-5 w-5 stroke-current stroke-[1.5] ${liked ? "fill-current" : "fill-none"}`}
        >
          <path d="M10 17S2.5 12.6 2.5 7.4A3.9 3.9 0 0 1 10 5.8a3.9 3.9 0 0 1 7.5 1.6C17.5 12.6 10 17 10 17Z" />
        </svg>
        <span>{likeLabel}</span>
        {count > 0 ? <span>{count}</span> : null}
      </button>
      {error ? (
        <p role="alert" className="text-sm text-danger">
          {error}
        </p>
      ) : null}
    </>
  );
}

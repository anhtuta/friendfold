"use client";

import Link from "next/link";
import { useRef, useState } from "react";

import { ApiError, setPostLiked, type LikeState, type Post } from "@/lib/api/client";
import { likeButtonName, likeError, likeLabel, likesCount, signInToLikeLabel } from "@/lib/copy";
import { errorTextClass, likedActionClass, linkClass, postActionClass } from "@/lib/styles";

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
      <p className="mr-2 flex min-h-11 flex-wrap items-center gap-x-2.5 text-[15px] font-semibold text-foreground">
        {count > 0 ? <span>{likesCount(count)}</span> : null}
        <Link href="/login" className={linkClass}>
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
        className={liked ? likedActionClass : postActionClass}
      >
        <svg
          aria-hidden="true"
          viewBox="0 0 20 20"
          className={`h-5 w-5 flex-none stroke-current stroke-[1.75] ${liked ? "fill-current" : "fill-none"}`}
        >
          <path d="M10 17S2.5 12.6 2.5 7.4A3.9 3.9 0 0 1 10 5.8a3.9 3.9 0 0 1 7.5 1.6C17.5 12.6 10 17 10 17Z" />
        </svg>
        <span>{likeLabel}</span>
        {count > 0 ? <span>{count}</span> : null}
      </button>
      {error ? (
        // Below the buttons, which stay where they are.
        <p role="alert" className={`${errorTextClass} order-last w-full`}>
          {error}
        </p>
      ) : null}
    </>
  );
}

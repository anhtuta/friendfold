"use client";

import { useEffect, useRef, useState } from "react";

import { ApiError, fetchComments, type Comment, type Post } from "@/lib/api/client";
import {
  appendComments,
  focusAfterRemoval,
  mergeReplies,
  removeComment,
  replaceComment,
} from "@/lib/commentThreads";
import {
  commentAddedStatus,
  commentDeletedLabel,
  commentsEmpty,
  commentsHeading,
  commentsLoadError,
  commentsMoreError,
  feedLoadingLabel,
  loadMoreLabel,
  replyAddedStatus,
  retryLabel,
} from "@/lib/copy";
import type { CommentsResult } from "@/lib/loadComments";
import { cardClass, cardHeadingClass, loadMoreRowClass, secondaryButtonClass } from "@/lib/styles";

import { CommentComposer } from "./CommentComposer";
import { commentElementId } from "./CommentItem";
import { CommentThread } from "./CommentThread";
import { ErrorLine } from "./ErrorLine";

type CommentListProps = {
  post: Pick<Post, "id" | "author">;
  /** The first page from the server. */
  initial: CommentsResult;
  /** A comment was added (+1) or deleted (-1). */
  onCountChange: (change: number) => void;
};

/** The composer and the post's comments, newest first. */
export function CommentList({ post, initial, onCountChange }: CommentListProps) {
  const loaded = initial.kind === "ok" ? initial.page : null;
  const [items, setItems] = useState<Comment[]>(loaded?.items ?? []);
  // undefined until the first page is loaded; null after the last one.
  const [cursor, setCursor] = useState(loaded?.nextCursor);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(loaded ? null : commentsLoadError);
  const [status, setStatus] = useState("");
  const heading = useRef<HTMLHeadingElement>(null);
  const more = useRef<HTMLButtonElement>(null);
  const focusNext = useRef<string | null>(null);
  // The list on the page now. A delete can finish after it changed.
  const latest = useRef(items);

  // Moves the focus once the list has changed on the page.
  useEffect(() => {
    latest.current = items;
    if (focusNext.current !== null) {
      (document.getElementById(focusNext.current) ?? heading.current)?.focus();
      focusNext.current = null;
    }
  }, [items, cursor]);

  async function load() {
    if (loading) {
      return;
    }
    setLoading(true);
    setStatus(feedLoadingLabel);
    try {
      const page = await fetchComments(post.id, cursor ?? undefined);
      // The button goes away with the last page. If it has focus, the first
      // new comment takes over.
      if (page.nextCursor === null && document.activeElement === more.current) {
        focusNext.current = commentElementId(page.items[0]?.id ?? "");
      }
      setItems((prev) => appendComments(prev, page.items));
      setCursor(page.nextCursor);
      setError(null);
    } catch (err) {
      const limited = err instanceof ApiError && err.code === "rate_limited";
      setError(
        limited ? err.message : cursor === undefined ? commentsLoadError : commentsMoreError,
      );
    } finally {
      setLoading(false);
      setStatus("");
    }
  }

  function removed(comment: Comment) {
    const before = latest.current;
    const left = removeComment(before, comment);
    focusNext.current = commentElementId(focusAfterRemoval(before, left, comment.id) ?? "");
    setItems((prev) => removeComment(prev, comment));
    setStatus(commentDeletedLabel);
    onCountChange(-1);
  }

  return (
    <section
      id="comments"
      aria-labelledby="comments-heading"
      className={`${cardClass} flex flex-col`}
    >
      <h2
        ref={heading}
        id="comments-heading"
        tabIndex={-1}
        className={`${cardHeadingClass} mb-4 focus:outline-none`}
      >
        {commentsHeading}
      </h2>
      <CommentComposer
        postId={post.id}
        onCreated={(comment) => {
          setItems((prev) => appendComments([comment], prev));
          setStatus(commentAddedStatus);
          onCountChange(1);
        }}
      />
      {items.length > 0 ? (
        <ul className="mt-6 flex flex-col gap-5">
          {items.map((comment) => (
            <li key={comment.id}>
              <CommentThread
                comment={comment}
                postAuthorId={post.author.id}
                onChanged={(saved) => {
                  setItems((prev) => replaceComment(prev, saved));
                }}
                onDeleted={removed}
                onReplied={(reply) => {
                  focusNext.current = commentElementId(reply.id);
                  setItems((prev) => mergeReplies(prev, comment.id, [reply]));
                  setStatus(replyAddedStatus);
                  onCountChange(1);
                }}
                onRepliesLoaded={(page, takeFocus) => {
                  if (takeFocus) {
                    focusNext.current = commentElementId(page.items[0]?.id ?? comment.id);
                  }
                  setItems((prev) => mergeReplies(prev, comment.id, page.items, page.nextCursor));
                }}
              />
            </li>
          ))}
        </ul>
      ) : null}
      {cursor === null && items.length === 0 ? (
        <p className="mt-5 text-muted">{commentsEmpty}</p>
      ) : null}
      {/* Always present, so screen readers announce what appears in it. */}
      <p role="status" className="sr-only">
        {status}
      </p>
      {cursor !== null ? (
        <div className={`${loadMoreRowClass(error !== null)} mt-5`}>
          {error ? <ErrorLine message={error} /> : null}
          {/* aria-disabled, because a disabled button would lose keyboard focus. */}
          <button
            ref={more}
            type="button"
            aria-disabled={loading}
            className={secondaryButtonClass}
            onClick={() => {
              void load();
            }}
          >
            {error ? retryLabel : loadMoreLabel}
          </button>
        </div>
      ) : null}
    </section>
  );
}

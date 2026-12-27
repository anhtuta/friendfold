"use client";

import { useRef, useState } from "react";

import { ApiError, createComment, fetchReplies, type Comment, type CommentPage } from "@/lib/api/client";
import {
  postSubmittingLabel,
  repliesLabel,
  repliesMoreError,
  replyLabel,
  replyPlaceholder,
  replyToLabel,
  retryLabel,
  viewMoreRepliesLabel,
} from "@/lib/copy";
import { loadMoreRowClass, secondaryButtonClass } from "@/lib/styles";

import { useAuth } from "./AuthProvider";
import { CommentForm } from "./CommentForm";
import { CommentItem, commentElementId } from "./CommentItem";
import { ErrorLine } from "./ErrorLine";

type CommentThreadProps = {
  /** A top-level comment, or its placeholder. */
  comment: Comment;
  postAuthorId: string;
  onChanged: (saved: Comment) => void;
  onDeleted: (comment: Comment) => void;
  onReplied: (reply: Comment) => void;
  /** More replies arrived. `takeFocus`: the button that had focus goes away. */
  onRepliesLoaded: (page: CommentPage, takeFocus: boolean) => void;
};

/** A comment with its replies, oldest first, and the box for a new one. */
export function CommentThread({
  comment,
  postAuthorId,
  onChanged,
  onDeleted,
  onReplied,
  onRepliesLoaded,
}: CommentThreadProps) {
  const { profile } = useAuth();
  const [replying, setReplying] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const more = useRef<HTMLButtonElement>(null);
  const { author } = comment;
  const replies = comment.replies?.items ?? [];
  const cursor = comment.replies?.nextCursor ?? null;
  const canReply = author !== null && Boolean(profile?.username);
  const showForm = replying && canReply;

  async function loadMore() {
    if (loading || cursor === null) {
      return;
    }
    setLoading(true);
    try {
      const page = await fetchReplies(comment.id, cursor);
      setError(null);
      onRepliesLoaded(page, page.nextCursor === null && document.activeElement === more.current);
    } catch (err) {
      const limited = err instanceof ApiError && err.code === "rate_limited";
      setError(limited ? err.message : repliesMoreError);
    } finally {
      setLoading(false);
    }
  }

  return (
    <>
      <CommentItem
        comment={comment}
        postAuthorId={postAuthorId}
        onChanged={onChanged}
        onDeleted={onDeleted}
        onReply={
          canReply && !showForm
            ? () => {
                setReplying(true);
              }
            : undefined
        }
      />
      {replies.length > 0 || cursor !== null || showForm ? (
        <div className="mt-3 ml-5 flex flex-col gap-3 border-l-2 border-border pl-5 max-[379px]:ml-2 max-[379px]:pl-3">
          {replies.length > 0 ? (
            <ul aria-label={repliesLabel} className="flex flex-col gap-3">
              {replies.map((reply) => (
                <li key={reply.id}>
                  <CommentItem
                    comment={reply}
                    isReply
                    postAuthorId={postAuthorId}
                    onChanged={onChanged}
                    onDeleted={onDeleted}
                  />
                </li>
              ))}
            </ul>
          ) : null}
          {cursor !== null ? (
            <div className={error ? loadMoreRowClass(true) : "flex"}>
              {error ? <ErrorLine message={error} /> : null}
              {/* aria-disabled, because a disabled button would lose keyboard focus. */}
              <button
                ref={more}
                type="button"
                aria-disabled={loading}
                className={secondaryButtonClass}
                onClick={() => {
                  void loadMore();
                }}
              >
                {error ? retryLabel : viewMoreRepliesLabel}
              </button>
            </div>
          ) : null}
          {showForm ? (
            <CommentForm
              label={replyToLabel(author.displayName)}
              placeholder={replyPlaceholder}
              submitLabel={replyLabel}
              pendingLabel={postSubmittingLabel}
              autoFocus
              onCancel={() => {
                setReplying(false);
                document.getElementById(commentElementId(comment.id))?.focus();
              }}
              onSubmit={async (body) => {
                onReplied(await createComment(comment.postId, { body, parentId: comment.id }));
                setReplying(false);
              }}
            />
          ) : null}
        </div>
      ) : null}
    </>
  );
}

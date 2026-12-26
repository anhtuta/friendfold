"use client";

import Link from "next/link";
import { useRef, useState } from "react";

import { deleteComment, updateComment, type Comment } from "@/lib/api/client";
import {
  commentDeletedLabel,
  commentOptionsLabel,
  deleteCommentConfirm,
  deletePostLabel,
  editCommentLabel,
  genericAuthError,
  keepCommentLabel,
  postEditedLabel,
  replyLabel,
  replyToLabel,
  saveEditLabel,
  savingLabel,
} from "@/lib/copy";
import {
  dangerConfirmButtonClass,
  errorTextClass,
  nameLinkClass,
  secondaryButtonClass,
} from "@/lib/styles";

import { useAuth } from "./AuthProvider";
import { Avatar } from "./Avatar";
import { CommentForm } from "./CommentForm";
import { PostMenu } from "./PostMenu";
import { PostTime } from "./PostTime";

type CommentItemProps = {
  comment: Comment;
  /** The post's author may delete any comment on it. */
  postAuthorId: string;
  /** An edit was saved. It comes without the comment's replies. */
  onChanged: (saved: Comment) => void;
  onDeleted: (comment: Comment) => void;
  /** Opens the reply box. Leave out where replying is not possible. */
  onReply?: () => void;
};

type Mode = "view" | "edit" | "confirmDelete";

/** The element to focus for a comment. */
export function commentElementId(id: string): string {
  return `comment-${id}`;
}

/** One comment, or the placeholder of a deleted one. */
export function CommentItem({
  comment,
  postAuthorId,
  onChanged,
  onDeleted,
  onReply,
}: CommentItemProps) {
  const { user } = useAuth();
  const [mode, setMode] = useState<Mode>("view");
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const self = useRef<HTMLElement>(null);
  const { author } = comment;
  const mine = user !== null && user.id === author?.id;
  const canDelete = mine || (user !== null && user.id === postAuthorId);

  // The button that was used goes away, so the comment takes the focus.
  function backToView() {
    setError(null);
    setMode("view");
    self.current?.focus();
  }

  async function remove() {
    setPending(true);
    setError(null);
    try {
      await deleteComment(comment.id);
      setMode("view"); // A placeholder may stay in this place.
      onDeleted(comment);
    } catch (err) {
      setError(err instanceof Error ? err.message : genericAuthError);
    } finally {
      setPending(false);
    }
  }

  return (
    <article
      ref={self}
      id={commentElementId(comment.id)}
      tabIndex={-1}
      aria-label={author ? undefined : commentDeletedLabel}
      aria-labelledby={author ? `${commentElementId(comment.id)}-author` : undefined}
      className="flex items-start gap-3 rounded-md"
    >
      {author ? (
        <>
          <Avatar userId={author.id} displayName={author.displayName} src={author.avatarUrl} size="sm" />
          <div className="min-w-0 flex-1">
            <p className="flex flex-wrap items-baseline gap-x-1.5 text-xs text-subtle">
              <Link
                id={`${commentElementId(comment.id)}-author`}
                href={`/u/${author.username}`}
                className={nameLinkClass}
              >
                {author.displayName}
              </Link>
              <PostTime iso={comment.createdAt} />
              {comment.editedAt ? (
                <>
                  <span aria-hidden="true">·</span>
                  <span>{postEditedLabel}</span>
                </>
              ) : null}
            </p>
            {mode === "edit" ? (
              <div className="mt-2">
                <CommentForm
                  label={editCommentLabel}
                  initialBody={comment.body ?? ""}
                  submitLabel={saveEditLabel}
                  pendingLabel={savingLabel}
                  autoFocus
                  onCancel={backToView}
                  onSubmit={async (body) => {
                    onChanged(await updateComment(comment.id, { body }));
                    backToView();
                  }}
                />
              </div>
            ) : (
              <p className="mt-0.5 whitespace-pre-wrap break-words text-foreground">
                {comment.body}
              </p>
            )}
            {onReply && mode === "view" ? (
              <button
                type="button"
                aria-label={replyToLabel(author.displayName)}
                onClick={onReply}
                className="-ml-2 mt-1 rounded-md px-2 py-1 text-xs font-medium text-subtle hover:bg-background hover:text-foreground"
              >
                {replyLabel}
              </button>
            ) : null}
            {mode === "confirmDelete" ? (
              <div role="alertdialog" aria-label={deleteCommentConfirm} className="mt-2">
                <p className="text-sm text-muted">{deleteCommentConfirm}</p>
                {error ? (
                  <p role="alert" className={`${errorTextClass} mt-1`}>
                    {error}
                  </p>
                ) : null}
                <div className="mt-2 flex gap-2">
                  <button
                    type="button"
                    className={dangerConfirmButtonClass}
                    disabled={pending}
                    onClick={() => {
                      void remove();
                    }}
                  >
                    {deletePostLabel}
                  </button>
                  <button
                    type="button"
                    className={secondaryButtonClass}
                    disabled={pending}
                    onClick={backToView}
                    autoFocus
                  >
                    {keepCommentLabel}
                  </button>
                </div>
              </div>
            ) : null}
          </div>
          {canDelete && mode === "view" ? (
            <PostMenu
              label={commentOptionsLabel(author.displayName)}
              onEdit={
                mine
                  ? () => {
                      setMode("edit");
                    }
                  : undefined
              }
              onDelete={() => {
                setMode("confirmDelete");
              }}
            />
          ) : null}
        </>
      ) : (
        <p className="text-sm italic text-subtle">{commentDeletedLabel}</p>
      )}
    </article>
  );
}

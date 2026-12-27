"use client";

import { useState } from "react";

import { deletePost, type Post } from "@/lib/api/client";
import { deletePostConfirm, deletePostLabel, genericAuthError, keepPostLabel } from "@/lib/copy";
import { dangerConfirmButtonClass, errorTextClass, secondaryButtonClass } from "@/lib/styles";

import { useAuth } from "./AuthProvider";
import { PostCard } from "./PostCard";
import { PostEditor } from "./PostEditor";
import { PostMenu } from "./PostMenu";

type PostItemProps = {
  post: Post;
  /** The current count, where comments can change while the post is shown. */
  commentCount?: number;
  onChanged?: (post: Post) => void;
  onDeleted?: (post: Post) => void;
};

type Mode = "view" | "edit" | "confirmDelete";

/** A post card with edit and delete for its author. Others see the plain card. */
export function PostItem({ post: initial, commentCount, onChanged, onDeleted }: PostItemProps) {
  const { user } = useAuth();
  const [saved, setPost] = useState(initial);
  const post = commentCount === undefined ? saved : { ...saved, commentCount };
  const [mode, setMode] = useState<Mode>("view");
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);

  if (!user || user.id !== post.author.id) {
    return <PostCard post={post} />;
  }

  async function remove() {
    setPending(true);
    setError(null);
    try {
      await deletePost(post.id);
      onDeleted?.(post);
    } catch (err) {
      setError(err instanceof Error ? err.message : genericAuthError);
      setPending(false);
    }
  }

  const menu =
    mode === "view" ? (
      <PostMenu
        onEdit={() => {
          setMode("edit");
        }}
        onDelete={() => {
          setMode("confirmDelete");
        }}
      />
    ) : null;

  let body: React.ReactNode;
  if (mode === "edit") {
    body = (
      <PostEditor
        post={post}
        onCancel={() => {
          setMode("view");
        }}
        onSaved={(edited) => {
          setPost(edited);
          setMode("view");
          onChanged?.(edited);
        }}
      />
    );
  } else if (mode === "confirmDelete") {
    body = (
      <div role="alertdialog" aria-label={deletePostConfirm} className="mt-4">
        <p className="font-semibold text-foreground">{deletePostConfirm}</p>
        {error ? (
          <p role="alert" className={`${errorTextClass} mt-2`}>
            {error}
          </p>
        ) : null}
        <div className="mt-3 flex flex-wrap gap-2">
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
            onClick={() => {
              setError(null);
              setMode("view");
            }}
            autoFocus
          >
            {keepPostLabel}
          </button>
        </div>
      </div>
    );
  }

  return (
    <PostCard post={post} menu={menu}>
      {body}
    </PostCard>
  );
}

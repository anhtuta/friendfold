"use client";

import Link from "next/link";

import { createComment, type Comment } from "@/lib/api/client";
import {
  commentLabel,
  commentPlaceholder,
  commentSubmitLabel,
  postSubmittingLabel,
  signInToCommentLabel,
} from "@/lib/copy";

import { useAuth } from "./AuthProvider";
import { CommentForm } from "./CommentForm";

type CommentComposerProps = {
  postId: string;
  onCreated: (comment: Comment) => void;
};

/** Writes a comment on a post. Signed-out visitors get a link instead. */
export function CommentComposer({ postId, onCreated }: CommentComposerProps) {
  const { user, profile, ready, connectionFailed, profileFailed } = useAuth();
  if (ready && !user) {
    return (
      <p className="text-sm">
        <Link
          href="/login"
          className="text-accent underline underline-offset-2 hover:text-foreground focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
        >
          {signInToCommentLabel}
        </Link>
      </p>
    );
  }
  if (!profile?.username) {
    // Holds the form's place while we find out, so the comments do not jump.
    return connectionFailed || profileFailed || profile ? null : (
      <div aria-hidden="true" className="h-[7.25rem]" />
    );
  }
  return (
    <CommentForm
      label={commentLabel}
      placeholder={commentPlaceholder}
      submitLabel={commentSubmitLabel}
      pendingLabel={postSubmittingLabel}
      onSubmit={async (body) => {
        onCreated(await createComment(postId, { body }));
      }}
    />
  );
}

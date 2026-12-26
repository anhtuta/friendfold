import Link from "next/link";
import type { ReactNode } from "react";

import type { Post } from "@/lib/api/client";
import { commentLinkName, commentSubmitLabel, photoByAlt, postEditedLabel } from "@/lib/copy";

import { Avatar } from "./Avatar";
import { LikeButton } from "./LikeButton";
import { PostPhotos } from "./PostPhotos";
import { PostTime } from "./PostTime";
import { PrivacyIcon } from "./PrivacyIcon";

type PostCardProps = {
  post: Post;
  /** Owner actions, shown at the top right. */
  menu?: ReactNode;
  /** Replaces the post text, e.g. with an edit form or a confirmation. */
  children?: ReactNode;
};

const linkClass =
  "underline-offset-2 hover:underline focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent";

export function PostCard({ post, menu, children }: PostCardProps) {
  const { author } = post;
  return (
    <article
      aria-labelledby={`post-${post.id}-author`}
      className="rounded-lg border border-border bg-surface p-4"
    >
      <header className="flex items-start gap-3">
        <Avatar displayName={author.displayName} src={author.avatarUrl} size="md" />
        <div className="min-w-0 flex-1">
          <Link
            id={`post-${post.id}-author`}
            href={`/u/${author.username}`}
            className={`font-medium text-foreground ${linkClass}`}
          >
            {author.displayName}
          </Link>
          <p className="flex flex-wrap items-center gap-x-1.5 text-xs text-subtle">
            <Link href={`/p/${post.id}`} className={linkClass}>
              <PostTime iso={post.createdAt} />
            </Link>
            {post.editedAt ? (
              <>
                <span aria-hidden="true">·</span>
                <span>{postEditedLabel}</span>
              </>
            ) : null}
            <span aria-hidden="true">·</span>
            <PrivacyIcon privacy={post.privacy} />
          </p>
        </div>
        {menu}
      </header>
      {children ?? (post.body !== "" ? (
        <p className="mt-3 whitespace-pre-wrap break-words text-foreground">
          {post.body}
        </p>
      ) : null)}
      <PostPhotos
        photos={post.photos}
        alt={post.body.trim() !== "" ? post.body : photoByAlt(author.displayName)}
      />
      <footer className="-mx-2 -mb-2 mt-3 flex flex-wrap items-center gap-x-4 px-2 [&>button]:-ml-2">
        <LikeButton post={post} />
        <Link
          href={`/p/${post.id}#comments`}
          aria-label={commentLinkName(post.commentCount)}
          className="flex items-center gap-1.5 rounded-md px-2 py-1 text-sm font-medium text-subtle hover:bg-background focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
        >
          <svg
            aria-hidden="true"
            viewBox="0 0 20 20"
            className="h-5 w-5 fill-none stroke-current stroke-[1.5]"
          >
            <path
              strokeLinejoin="round"
              d="M4.5 3.5h11a2 2 0 0 1 2 2v6a2 2 0 0 1-2 2H10l-4 3.5v-3.5H4.5a2 2 0 0 1-2-2v-6a2 2 0 0 1 2-2Z"
            />
          </svg>
          <span>{commentSubmitLabel}</span>
          {post.commentCount > 0 ? <span>{post.commentCount}</span> : null}
        </Link>
      </footer>
    </article>
  );
}

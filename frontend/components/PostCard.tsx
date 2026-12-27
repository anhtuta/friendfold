import Link from "next/link";
import type { ReactNode } from "react";

import type { Post } from "@/lib/api/client";
import { commentLinkName, commentSubmitLabel, photoByAlt, postEditedLabel } from "@/lib/copy";
import { cardClass, postActionClass, postAuthorClass } from "@/lib/styles";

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

export function PostCard({ post, menu, children }: PostCardProps) {
  const { author } = post;
  return (
    <article aria-labelledby={`post-${post.id}-author`} className={cardClass}>
      <header className="flex items-center gap-3">
        <Avatar userId={author.id} displayName={author.displayName} src={author.avatarUrl} size="md" />
        <div className="min-w-0 flex-1">
          <Link
            id={`post-${post.id}-author`}
            href={`/u/${author.username}`}
            className={postAuthorClass}
          >
            {author.displayName}
          </Link>
          <p className="flex flex-wrap items-center gap-x-[7px] text-sm text-subtle">
            <Link href={`/p/${post.id}`} className="underline-offset-3 hover:underline">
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
        <p
          className={`mt-4 wrap-break-word whitespace-pre-wrap text-foreground ${
            post.photos.length > 0 ? "text-[17px] leading-[26px]" : "text-xl leading-[29px] font-medium"
          }`}
        >
          {post.body}
        </p>
      ) : null)}
      <PostPhotos
        photos={post.photos}
        alt={post.body.trim() !== "" ? post.body : photoByAlt(author.displayName)}
      />
      <footer className="mt-4 flex flex-wrap items-center gap-2">
        <LikeButton post={post} />
        <Link
          href={`/p/${post.id}#comments`}
          aria-label={commentLinkName(post.commentCount)}
          className={postActionClass}
        >
          <svg
            aria-hidden="true"
            viewBox="0 0 20 20"
            className="h-5 w-5 flex-none fill-none stroke-current stroke-[1.75]"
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

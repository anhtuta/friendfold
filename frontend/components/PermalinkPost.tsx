"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";

import type { Post } from "@/lib/api/client";
import type { CommentsResult } from "@/lib/loadComments";

import { CommentList } from "./CommentList";
import { PostItem } from "./PostItem";

type PermalinkPostProps = {
  post: Post;
  comments: CommentsResult;
};

/**
 * The post on its own page, with its comments. Deleting the post goes back to
 * the author's profile.
 */
export function PermalinkPost({ post, comments }: PermalinkPostProps) {
  const router = useRouter();
  const [commentCount, setCommentCount] = useState(post.commentCount);
  return (
    <div className="flex flex-col gap-4">
      <PostItem
        post={post}
        commentCount={commentCount}
        onDeleted={(deleted) => {
          router.replace(`/u/${deleted.author.username}`);
        }}
      />
      <CommentList
        post={post}
        initial={comments}
        onCountChange={(change) => {
          setCommentCount((count) => Math.max(0, count + change));
        }}
      />
    </div>
  );
}

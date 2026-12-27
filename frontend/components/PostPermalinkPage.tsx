import type { Post } from "@/lib/api/client";
import { postNotFoundBody, postNotFoundHeading } from "@/lib/copy";
import type { CommentsResult } from "@/lib/loadComments";
import { columnWidthClass } from "@/lib/styles";

import { PermalinkPost } from "./PermalinkPost";
import { StatusPage } from "./StatusPage";

type PostPermalinkPageProps = {
  /** null when the post is missing, deleted, or hidden from this viewer. */
  post: Post | null;
  comments: CommentsResult;
};

export function PostPermalinkPage({ post, comments }: PostPermalinkPageProps) {
  if (post === null) {
    return (
      <StatusPage kind="missing" heading={postNotFoundHeading} message={postNotFoundBody} />
    );
  }
  return (
    <main className={`${columnWidthClass} pt-8 pb-16`}>
      <h1 className="sr-only">{`Post by ${post.author.displayName}`}</h1>
      <PermalinkPost post={post} comments={comments} />
    </main>
  );
}

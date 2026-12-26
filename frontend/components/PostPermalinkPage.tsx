import type { Post } from "@/lib/api/client";
import { postNotFoundBody, postNotFoundHeading } from "@/lib/copy";
import type { CommentsResult } from "@/lib/loadComments";
import { columnWidthClass } from "@/lib/styles";

import { PermalinkPost } from "./PermalinkPost";

type PostPermalinkPageProps = {
  /** null when the post is missing, deleted, or hidden from this viewer. */
  post: Post | null;
  comments: CommentsResult;
};

export function PostPermalinkPage({ post, comments }: PostPermalinkPageProps) {
  if (post === null) {
    return (
      <main className={`${columnWidthClass} py-16`}>
        <h1 className="text-2xl font-semibold text-foreground">{postNotFoundHeading}</h1>
        <p className="mt-2 text-muted">{postNotFoundBody}</p>
      </main>
    );
  }
  return (
    <main className={`${columnWidthClass} py-10`}>
      <h1 className="sr-only">{`Post by ${post.author.displayName}`}</h1>
      <PermalinkPost post={post} comments={comments} />
    </main>
  );
}

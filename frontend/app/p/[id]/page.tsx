import { cookies, headers } from "next/headers";

import { PostPermalinkPage } from "@/components/PostPermalinkPage";
import { StatusPage } from "@/components/StatusPage";
import { postRateLimitedBody, postRateLimitedHeading, productName } from "@/lib/copy";
import { loadComments } from "@/lib/loadComments";
import { loadPost } from "@/lib/loadPost";

type PageProps = {
  params: Promise<{ id: string }>;
};

export const metadata = { title: `Post · ${productName}` };

export default async function Page({ params }: PageProps) {
  const { id } = await params;
  const cookieStore = await cookies();
  const headerStore = await headers();
  const visitor = {
    sessionId: cookieStore.get("friendfold_session")?.value,
    forwardedFor: headerStore.get("x-forwarded-for"),
  };
  const [result, comments] = await Promise.all([loadPost(id, visitor), loadComments(id, visitor)]);
  if (result.kind === "rateLimited") {
    return (
      <StatusPage
        kind="limited"
        heading={postRateLimitedHeading}
        message={postRateLimitedBody}
      />
    );
  }
  return <PostPermalinkPage post={result.kind === "ok" ? result.post : null} comments={comments} />;
}

import { cookies, headers } from "next/headers";

import { PostPermalinkPage } from "@/components/PostPermalinkPage";
import { postRateLimitedBody, postRateLimitedHeading, productName } from "@/lib/copy";
import { loadComments } from "@/lib/loadComments";
import { loadPost } from "@/lib/loadPost";
import { columnWidthClass } from "@/lib/styles";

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
      <main className={`${columnWidthClass} py-16`}>
        <h1 className="text-2xl font-semibold text-foreground">{postRateLimitedHeading}</h1>
        <p className="mt-2 text-muted">{postRateLimitedBody}</p>
      </main>
    );
  }
  return <PostPermalinkPage post={result.kind === "ok" ? result.post : null} comments={comments} />;
}

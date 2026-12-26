import { cookies, headers } from "next/headers";

import { HomePage } from "@/components/HomePage";
import { loadFeed } from "@/lib/loadFeed";

// Next.js App Router requires a default export from app/page.tsx.
export default async function Page() {
  const cookieStore = await cookies();
  const headerStore = await headers();
  const feed = await loadFeed({
    sessionId: cookieStore.get("friendfold_session")?.value,
    forwardedFor: headerStore.get("x-forwarded-for"),
  });
  return <HomePage feed={feed} />;
}

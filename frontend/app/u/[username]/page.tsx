import { cookies, headers } from "next/headers";

import { ProfilePage } from "@/components/ProfilePage";
import { ProfileRateLimited } from "@/components/ProfileRateLimited";
import { productName } from "@/lib/copy";
import { loadPublicProfile } from "@/lib/loadPublicProfile";

type PageProps = {
  params: Promise<{ username: string }>;
};

export async function generateMetadata({ params }: PageProps) {
  const { username } = await params;
  return { title: `${username} · ${productName}` };
}

export default async function Page({ params }: PageProps) {
  const { username } = await params;
  const cookieStore = await cookies();
  const headerStore = await headers();
  const result = await loadPublicProfile(username, {
    sessionId: cookieStore.get("friendfold_session")?.value,
    forwardedFor: headerStore.get("x-forwarded-for"),
  });
  if (result.kind === "rateLimited") {
    return <ProfileRateLimited />;
  }
  return (
    <ProfilePage profile={result.kind === "ok" ? result.profile : null} />
  );
}

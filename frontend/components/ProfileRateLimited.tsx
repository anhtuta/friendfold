import { profileRateLimitedBody, profileRateLimitedHeading } from "@/lib/copy";

export function ProfileRateLimited() {
  return (
    <main className="mx-auto max-w-xl px-6 py-16">
      <h1 className="text-2xl font-semibold text-foreground">
        {profileRateLimitedHeading}
      </h1>
      <p className="mt-2 text-muted">{profileRateLimitedBody}</p>
    </main>
  );
}

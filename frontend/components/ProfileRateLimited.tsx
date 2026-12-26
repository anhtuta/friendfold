import { profileRateLimitedBody, profileRateLimitedHeading } from "@/lib/copy";
import { columnWidthClass } from "@/lib/styles";

export function ProfileRateLimited() {
  return (
    <main className={`${columnWidthClass} py-16`}>
      <h1 className="text-2xl font-semibold text-foreground">
        {profileRateLimitedHeading}
      </h1>
      <p className="mt-2 text-muted">{profileRateLimitedBody}</p>
    </main>
  );
}

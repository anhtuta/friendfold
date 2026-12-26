import { profileRateLimitedBody, profileRateLimitedHeading } from "@/lib/copy";

import { StatusPage } from "./StatusPage";

export function ProfileRateLimited() {
  return (
    <StatusPage
      kind="limited"
      heading={profileRateLimitedHeading}
      message={profileRateLimitedBody}
    />
  );
}

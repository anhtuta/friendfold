import type { PublicProfile } from "@/lib/api/client";
import { apiBaseUrl } from "@/lib/apiBaseUrl";

export type PublicProfileResult =
  | { kind: "ok"; profile: PublicProfile }
  | { kind: "notFound" }
  | { kind: "rateLimited" };

type Visitor = {
  sessionId: string | undefined;
  forwardedFor: string | null;
};

const usernamePattern = /^[A-Za-z0-9_]{3,20}$/;

/**
 * Loads a profile from the Next.js server on behalf of a visitor. Forwarding
 * the visitor's address keeps the API from counting every visitor as this
 * server; the API believes it only if this server is in TRUSTED_PROXIES.
 */
export async function loadPublicProfile(
  username: string,
  visitor: Visitor,
  fetchImpl: typeof fetch = fetch,
): Promise<PublicProfileResult> {
  if (!usernamePattern.test(username)) {
    return { kind: "notFound" };
  }
  const headers = new Headers({ Accept: "application/json" });
  if (visitor.sessionId) {
    headers.set("Cookie", `friendfold_session=${visitor.sessionId}`);
  }
  if (visitor.forwardedFor) {
    headers.set("X-Forwarded-For", visitor.forwardedFor);
  }
  const res = await fetchImpl(
    `${apiBaseUrl()}/v1/users/${encodeURIComponent(username)}`,
    { headers, cache: "no-store" },
  );
  if (res.status === 404 || res.status === 400) {
    return { kind: "notFound" };
  }
  if (res.status === 429) {
    return { kind: "rateLimited" };
  }
  if (!res.ok) {
    throw new Error("profile lookup failed");
  }
  return { kind: "ok", profile: (await res.json()) as PublicProfile };
}

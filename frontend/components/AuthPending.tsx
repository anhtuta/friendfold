"use client";

import {
  authLoadingLabel,
  connectionErrorBody,
  connectionErrorHeading,
} from "@/lib/copy";

import { useAuth } from "./AuthProvider";
import { LoadError } from "./LoadError";

/** What a signed-in page shows until it knows who the user is. */
export function AuthPending() {
  const { connectionFailed } = useAuth();
  if (connectionFailed) {
    return (
      <LoadError heading={connectionErrorHeading} message={connectionErrorBody} />
    );
  }
  return <p className="text-sm text-muted">{authLoadingLabel}</p>;
}

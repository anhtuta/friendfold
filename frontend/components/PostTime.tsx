"use client";

import { useSyncExternalStore } from "react";

import { formatPostTime } from "@/lib/formatPostTime";

type PostTimeProps = {
  iso: string;
};

function subscribe(): () => void {
  return () => {};
}

/**
 * Shows the time in the viewer's own locale and time zone. The server does
 * not know them, so the server render (and hydration) uses UTC and the
 * browser switches to local time right after.
 */
export function PostTime({ iso }: PostTimeProps) {
  const inBrowser = useSyncExternalStore(
    subscribe,
    () => true,
    () => false,
  );
  const text = inBrowser ? formatPostTime(iso) : formatPostTime(iso, "en-GB", "UTC");
  return <time dateTime={iso}>{text}</time>;
}

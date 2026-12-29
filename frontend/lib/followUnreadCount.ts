import { publicApiBaseUrl } from "@/lib/publicApiBaseUrl";

/** How often to ask for the count while there is no stream. */
const pollEveryMs = 30_000;

const maxRetryMs = 60_000;

/** A stream that lasted this long was fine, so the next retry is quick again. */
const steadyMs = 30_000;

type Follower = {
  /** Asks the API for the count. */
  poll: () => void;
  /** The stream sent the count: on connecting, and after every change. */
  onCount: (count: number) => void;
};

function readCount(data: unknown): number | null {
  try {
    const value: unknown = JSON.parse(String(data));
    if (typeof value === "object" && value !== null && "unreadCount" in value) {
      return typeof value.unreadCount === "number" ? value.unreadCount : null;
    }
  } catch {
    // Not from our API. Polling goes on.
  }
  return null;
}

/**
 * Follows the signed-in user's unread count until the returned function is
 * called. It polls until the stream sends its first count, and again whenever
 * the stream is down (ADR 0013).
 */
export function followUnreadCount({ poll, onCount }: Follower): () => void {
  let source: EventSource | undefined;
  let pollTimer: ReturnType<typeof setInterval> | undefined;
  let retryTimer: ReturnType<typeof setTimeout> | undefined;
  let failures = 0;

  function startPolling() {
    poll();
    pollTimer = setInterval(poll, pollEveryMs);
  }

  function connect() {
    const stream = new EventSource(`${publicApiBaseUrl()}/v1/notifications/stream`, {
      withCredentials: true,
    });
    source = stream;
    let liveSince: number | null = null;
    stream.addEventListener("unread", (event) => {
      const count = readCount(event.data);
      if (count === null) {
        return;
      }
      if (liveSince === null) {
        liveSince = Date.now();
        clearInterval(pollTimer);
      }
      onCount(count);
    });
    stream.addEventListener("error", () => {
      // The browser's own retries are frequent, and stop after some errors.
      stream.close();
      if (liveSince !== null) {
        if (Date.now() - liveSince >= steadyMs) {
          failures = 0;
        }
        startPolling(); // Also finds out if the session ended.
      }
      const delay = Math.min(maxRetryMs, 1000 * 2 ** failures);
      failures++;
      // Spread out, because a restart of the API ends many streams at once.
      retryTimer = setTimeout(connect, delay * (0.5 + Math.random() / 2));
    });
  }

  startPolling();
  if (typeof EventSource !== "undefined") {
    connect();
  }
  return () => {
    source?.close();
    clearInterval(pollTimer);
    clearTimeout(retryTimer);
  };
}

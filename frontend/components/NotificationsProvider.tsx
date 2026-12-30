"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";

import {
  ApiError,
  fetchNotifications,
  fetchUnreadCount,
  markAllNotificationsRead,
  markNotificationRead,
  type Notification,
} from "@/lib/api/client";
import { unreadStatus } from "@/lib/copy";
import { followUnreadCount } from "@/lib/followUnreadCount";
import { appendPage, mergeFirstPage } from "@/lib/notifications";

import { useAuth } from "./AuthProvider";

/**
 * The shortest time between two reloads of a list on screen. A popular post
 * would otherwise use up the rate limit.
 */
const reloadGapMs = 5_000;

/** The API stops counting here. */
const maxUnread = 100;

type State = {
  /** null until it is known. */
  unreadCount: number | null;
  /** What screen readers hear when the count changes. */
  announcement: string;
  items: Notification[];
  /** undefined until the first page is loaded; null after the last one. */
  cursor: string | null | undefined;
  /** Only about a list that is not loaded yet. "retrying" is after an error. */
  status: "idle" | "loading" | "retrying" | "error" | "rateLimited";
  /** About loading the next page. "retrying" is after an error. */
  moreStatus: "idle" | "loading" | "retrying" | "error" | "rateLimited";
  /** The last "Mark all as read" failed. */
  saveFailed: boolean;
  /** How many notifications were opened. Pages use it to reload what they show. */
  openedCount: number;
};

type NotificationsValue = State & {
  /** Loads the list and keeps it up to date until the returned function is called. */
  watchList: () => () => void;
  retry: () => void;
  loadMore: () => Promise<void>;
  /** Call when a notification is opened. Marks it as read. */
  open: (notification: Notification) => void;
  markAllRead: () => void;
};

const initialState: State = {
  unreadCount: null,
  announcement: "",
  items: [],
  cursor: undefined,
  status: "idle",
  moreStatus: "idle",
  saveFailed: false,
  openedCount: 0,
};

function noWrites() {
  return {
    started: 0,
    pending: 0,
    /** Called once no write is pending. */
    waiting: [] as (() => void)[],
    /** The last count the stream sent while a write was pending. */
    heard: null as number | null,
  };
}

const NotificationsContext = createContext<NotificationsValue | null>(null);

/** The unread count and the notifications, shared by everything that shows them. */
export function useNotifications(): NotificationsValue {
  const value = useContext(NotificationsContext);
  if (!value) {
    throw new Error("useNotifications must be used within NotificationsProvider");
  }
  return value;
}

function withCount(state: State, unreadCount: number): State {
  const changed = state.unreadCount !== null && state.unreadCount !== unreadCount;
  return {
    ...state,
    unreadCount,
    announcement: changed ? unreadStatus(unreadCount) : state.announcement,
  };
}

export function NotificationsProvider({ children }: { children: ReactNode }) {
  const { user, profile, refresh: refreshAuth } = useAuth();
  // Someone without a username sees no bell, so there is nothing to load.
  const userId = user && profile?.username ? user.id : null;

  const [state, setState] = useState(initialState);
  const [owner, setOwner] = useState(userId);
  if (owner !== userId) {
    setOwner(userId);
    setState(initialState);
  }

  // The state after every update so far, for code that runs between renders.
  const latest = useRef(initialState);
  // A new object for each user, so answers meant for the previous one are dropped.
  const session = useRef({});
  // A read that overlaps a write may or may not include it, so it is not used.
  const writes = useRef(noWrites());
  const list = useRef({ watchers: 0, loading: false, stale: false });
  // Numbers each count, in the order polls start and the stream sends. `shown` is
  // the newest one used, so a poll that is answered late does not replace it.
  const counts = useRef({ last: 0, shown: 0 });

  const update = useCallback((change: (prev: State) => State) => {
    latest.current = change(latest.current);
    setState(latest.current);
  }, []);

  const loadList = useCallback(async () => {
    if (list.current.loading) {
      return;
    }
    const mine = session.current;
    list.current.loading = true;
    update((prev) => ({
      ...prev,
      status:
        prev.cursor !== undefined ? "idle" : prev.status === "error" ? "retrying" : "loading",
    }));
    try {
      do {
        list.current.stale = false;
        const { started } = writes.current;
        const page = await fetchNotifications();
        if (session.current !== mine) {
          return;
        }
        if (writes.current.started !== started || writes.current.pending > 0) {
          list.current.stale = true;
          continue;
        }
        update((prev) => ({
          ...prev,
          ...mergeFirstPage(prev, page),
          status: "idle",
        }));
        // While a write is pending, finishing it loads the list again.
      } while (list.current.stale && writes.current.pending === 0);
    } catch (err) {
      if (session.current !== mine) {
        return;
      }
      // A list that is already shown stays, and the next check tries again.
      list.current.stale = true;
      const limited = err instanceof ApiError && err.code === "rate_limited";
      update((prev) => ({
        ...prev,
        status: prev.cursor !== undefined ? "idle" : limited ? "rateLimited" : "error",
      }));
      if (err instanceof ApiError && err.status === 401) {
        void refreshAuth(); // The session ended.
      }
    } finally {
      if (session.current === mine) {
        list.current.loading = false;
      }
    }
  }, [refreshAuth, update]);

  const loadMore = useCallback(async () => {
    const { cursor, moreStatus } = latest.current;
    if (!cursor || moreStatus === "loading" || moreStatus === "retrying") {
      return;
    }
    const mine = session.current;
    update((prev) => ({ ...prev, moreStatus: moreStatus === "idle" ? "loading" : "retrying" }));
    try {
      for (;;) {
        const { started } = writes.current;
        const page = await fetchNotifications(cursor);
        if (session.current !== mine) {
          return;
        }
        if (writes.current.pending > 0) {
          await new Promise<void>((resolve) => writes.current.waiting.push(resolve));
        }
        if (writes.current.started !== started) {
          continue;
        }
        update((prev) => ({
          ...prev,
          // A newer first page may have replaced the list meanwhile.
          ...(prev.cursor === cursor ? appendPage(prev.items, page) : {}),
          moreStatus: "idle",
        }));
        return;
      }
    } catch (err) {
      if (session.current !== mine) {
        return;
      }
      const limited = err instanceof ApiError && err.code === "rate_limited";
      update((prev) => ({ ...prev, moreStatus: limited ? "rateLimited" : "error" }));
      if (err instanceof ApiError && err.status === 401) {
        void refreshAuth();
      }
    }
  }, [refreshAuth, update]);

  /** Loads a list that is on screen again if it may have changed. */
  const reloadList = useCallback(() => {
    // A list that failed to load has its own retry button.
    if (list.current.stale && list.current.watchers > 0 && latest.current.cursor !== undefined) {
      void loadList();
    }
  }, [loadList]);

  const loadCount = useCallback(async () => {
    const mine = session.current;
    const { started } = writes.current;
    const number = ++counts.current.last;
    let count: number;
    try {
      count = await fetchUnreadCount();
    } catch (err) {
      if (session.current === mine && err instanceof ApiError && err.status === 401) {
        void refreshAuth();
      }
      return; // The badge keeps the last count, and the next check tries again.
    }
    if (
      session.current !== mine ||
      writes.current.started !== started ||
      writes.current.pending > 0 ||
      number < counts.current.shown
    ) {
      return;
    }
    counts.current.shown = number;
    if (count !== latest.current.unreadCount) {
      list.current.stale = true;
    }
    update((prev) => withCount(prev, count));
    reloadList();
  }, [refreshAuth, reloadList, update]);

  useEffect(() => {
    if (userId === null) {
      return;
    }
    let stopFollowing: (() => void) | undefined;
    let reloadTimer: ReturnType<typeof setTimeout> | undefined;
    function reloadSoon() {
      if (reloadTimer !== undefined) {
        return; // It reloads when the time is up.
      }
      reloadList();
      reloadTimer = setTimeout(() => {
        reloadTimer = undefined;
        if (list.current.stale && list.current.watchers > 0) {
          reloadSoon();
        }
      }, reloadGapMs);
    }
    function onCount(count: number) {
      counts.current.shown = ++counts.current.last;
      // Something can change without changing the count, such as another like.
      list.current.stale = true;
      if (writes.current.pending > 0) {
        writes.current.heard = count;
        return;
      }
      update((prev) => withCount(prev, count));
      reloadSoon();
    }
    // Only a tab on screen holds a stream: browsers allow few connections.
    function onVisibilityChange() {
      stopFollowing?.();
      stopFollowing = undefined;
      if (document.visibilityState === "visible") {
        stopFollowing = followUnreadCount({ poll: () => void loadCount(), onCount });
      }
    }
    onVisibilityChange();
    document.addEventListener("visibilitychange", onVisibilityChange);
    return () => {
      stopFollowing?.();
      clearTimeout(reloadTimer);
      document.removeEventListener("visibilitychange", onVisibilityChange);
      session.current = {};
      latest.current = initialState;
      writes.current = noWrites();
      list.current = { watchers: list.current.watchers, loading: false, stale: false };
    };
  }, [userId, loadCount, reloadList, update]);

  /** Runs a write. `undo` puts back what the caller changed before it. */
  const write = useCallback(
    async (send: () => Promise<number>, undo: (err: unknown) => void) => {
      const mine = session.current;
      const mineWrites = writes.current;
      mineWrites.started++;
      mineWrites.pending++;
      let count: number | null = null;
      try {
        count = await send();
      } catch (err) {
        if (session.current === mine) {
          undo(err);
          if (err instanceof ApiError && err.status === 401) {
            void refreshAuth();
          }
        }
      }
      mineWrites.pending--;
      if (session.current !== mine || mineWrites.pending > 0) {
        return;
      }
      for (const go of mineWrites.waiting.splice(0)) {
        go();
      }
      if (count !== null) {
        const known = count;
        update((prev) => withCount(prev, known));
      }
      const { heard } = mineWrites;
      mineWrites.heard = null;
      if (heard !== null && heard !== count) {
        void loadCount(); // Either one can be the newer.
      }
      if (list.current.stale && list.current.watchers > 0) {
        void loadList();
      }
    },
    [loadCount, loadList, refreshAuth, update],
  );

  const open = useCallback(
    (notification: Notification) => {
      update((prev) => ({ ...prev, openedCount: prev.openedCount + 1 }));
      const { id } = notification;
      if (latest.current.items.find((n) => n.id === id)?.readAt !== null) {
        return;
      }
      const readAt = new Date().toISOString();
      const before = latest.current.unreadCount;
      // 100 means "100 or more", so one less may still be 100.
      const change = before !== null && before > 0 && before < maxUnread ? 1 : 0;
      update((prev) => ({
        ...withCount(prev, (prev.unreadCount ?? 0) - change),
        items: prev.items.map((n) => (n.id === id ? { ...n, readAt } : n)),
      }));
      void write(
        () => markNotificationRead(id),
        (err) => {
          if (err instanceof ApiError && err.status === 404) {
            // Its cause is gone, so it is not unread any more.
            list.current.stale = true;
            return;
          }
          update((prev) => ({
            ...withCount(prev, (prev.unreadCount ?? 0) + change),
            items: prev.items.map((n) =>
              n.id === id && n.readAt === readAt ? { ...n, readAt: null } : n,
            ),
          }));
        },
      );
    },
    [update, write],
  );

  const markAllRead = useCallback(() => {
    const readAt = new Date().toISOString();
    const before = latest.current.unreadCount ?? 0;
    update((prev) => ({
      ...withCount(prev, 0),
      items: prev.items.map((n) => (n.readAt === null ? { ...n, readAt } : n)),
      saveFailed: false,
    }));
    void write(markAllNotificationsRead, () => {
      update((prev) => ({
        ...withCount(prev, before),
        items: prev.items.map((n) => (n.readAt === readAt ? { ...n, readAt: null } : n)),
        saveFailed: true,
      }));
    });
  }, [update, write]);

  const watchList = useCallback(() => {
    list.current.watchers++;
    update((prev) => ({ ...prev, saveFailed: false }));
    void loadList();
    return () => {
      list.current.watchers--;
    };
  }, [loadList, update]);

  const retry = useCallback(() => {
    void loadList();
  }, [loadList]);

  const value = useMemo(
    () => ({ ...state, watchList, retry, loadMore, open, markAllRead }),
    [state, watchList, retry, loadMore, open, markAllRead],
  );

  return <NotificationsContext.Provider value={value}>{children}</NotificationsContext.Provider>;
}

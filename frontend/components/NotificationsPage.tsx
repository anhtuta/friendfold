"use client";

import { useRouter } from "next/navigation";
import { useEffect, useRef } from "react";

import {
  feedLoadingLabel,
  loadMoreLabel,
  notificationsEmpty,
  notificationsHeading,
  notificationsLoadError,
  notificationsMoreError,
  notificationsRateLimited,
  notificationsSaveError,
  retryLabel,
} from "@/lib/copy";
import {
  cardClass,
  columnWidthClass,
  largePageHeadingClass,
  loadMoreRowClass,
  primaryButtonClass,
  secondaryButtonClass,
} from "@/lib/styles";

import { AuthPending } from "./AuthPending";
import { useAuth } from "./AuthProvider";
import { ErrorLine } from "./ErrorLine";
import { MarkAllReadButton } from "./MarkAllReadButton";
import { NotificationItem } from "./NotificationItem";
import { useNotifications } from "./NotificationsProvider";

/** All notifications, latest activity first. */
export function NotificationsPage() {
  const router = useRouter();
  const { user, ready } = useAuth();
  const { items, cursor, status, moreStatus, saveFailed, watchList, retry, loadMore } =
    useNotifications();
  const list = useRef<HTMLUListElement>(null);
  // Where the page that is loading starts.
  const focusFrom = useRef<number | null>(null);
  const signedIn = ready && user !== null;

  useEffect(() => {
    if (ready && !user) {
      router.replace("/login");
    }
  }, [ready, user, router]);

  useEffect(() => {
    if (signedIn) {
      return watchList();
    }
  }, [signedIn, watchList]);

  // The button goes away with the last page. If it had the focus, nothing has it
  // now, so the first new notification takes over.
  useEffect(() => {
    if (
      cursor === null &&
      focusFrom.current !== null &&
      document.activeElement === document.body
    ) {
      const rows = list.current?.querySelectorAll("a");
      (rows?.[focusFrom.current] ?? rows?.[rows.length - 1])?.focus();
    }
    focusFrom.current = null;
  }, [cursor]);

  if (!signedIn) {
    return (
      <main className={`${columnWidthClass} flex grow flex-col justify-center py-16`}>
        <AuthPending />
      </main>
    );
  }

  const failed = status === "error" || status === "retrying";
  const moreFailed = moreStatus === "error" || moreStatus === "retrying";
  const loadingMore = moreStatus === "loading" || moreStatus === "retrying";

  return (
    <main className={`${columnWidthClass} pt-12 pb-16`}>
      <div className="mb-6 flex flex-wrap items-center justify-between gap-3">
        <h1 className={largePageHeadingClass}>{notificationsHeading}</h1>
        {items.length > 0 ? (
          <div className="-mx-3">
            <MarkAllReadButton />
          </div>
        ) : null}
      </div>
      <div className="flex flex-col gap-5">
        {saveFailed ? <ErrorLine message={notificationsSaveError} /> : null}
        {items.length > 0 ? (
          <ul ref={list} className="card-line rounded-3xl bg-surface p-3">
            {items.map((n) => (
              <li key={n.id}>
                <NotificationItem notification={n} size="large" />
              </li>
            ))}
          </ul>
        ) : null}
        {/* Always present, so screen readers announce what appears in it. */}
        <div role="status" className="text-muted empty:-mb-5">
          {status === "loading" || loadingMore ? (
            <p className={loadingMore ? "sr-only" : `${cardClass} px-6`}>{feedLoadingLabel}</p>
          ) : null}
          {status === "rateLimited" || moreStatus === "rateLimited" ? (
            <p className={`${cardClass} px-6`}>{notificationsRateLimited}</p>
          ) : null}
          {cursor === null && items.length === 0 ? (
            <p className={`${cardClass} px-6`}>{notificationsEmpty}</p>
          ) : null}
        </div>
        {failed ? (
          <div className={`${cardClass} ${loadMoreRowClass(true)} px-6`}>
            <ErrorLine message={notificationsLoadError} />
            <button
              type="button"
              // Not disabled, so it keeps the keyboard focus while it works.
              aria-disabled={status === "retrying"}
              onClick={retry}
              className={`${primaryButtonClass} ml-auto`}
            >
              {retryLabel}
            </button>
          </div>
        ) : null}
        {cursor ? (
          <div
            className={
              moreFailed ? `${cardClass} ${loadMoreRowClass(true)} px-6` : loadMoreRowClass(false)
            }
          >
            {moreFailed ? <ErrorLine message={notificationsMoreError} /> : null}
            <button
              type="button"
              aria-disabled={loadingMore}
              onClick={() => {
                focusFrom.current = items.length;
                void loadMore();
              }}
              className={moreFailed ? `${primaryButtonClass} ml-auto` : secondaryButtonClass}
            >
              {moreFailed ? retryLabel : loadMoreLabel}
            </button>
          </div>
        ) : null}
      </div>
    </main>
  );
}

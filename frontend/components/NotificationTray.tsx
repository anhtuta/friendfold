"use client";

import Link from "next/link";
import { useEffect } from "react";

import {
  feedLoadingLabel,
  notificationsEmpty,
  notificationsHeading,
  notificationsLoadError,
  notificationsRateLimited,
  notificationsSaveError,
  retryLabel,
  seeAllNotificationsLabel,
} from "@/lib/copy";
import { cardHeadingClass, primaryButtonClass, textButtonClass, trayClass } from "@/lib/styles";

import { ErrorLine } from "./ErrorLine";
import { MarkAllReadButton } from "./MarkAllReadButton";
import { NotificationItem } from "./NotificationItem";
import { useNotifications } from "./NotificationsProvider";

/** The rest is on the page. */
const trayItems = 20;

type NotificationTrayProps = {
  id: string;
  /** Closes the tray, after a link in it was opened. */
  onClose: () => void;
};

/** The latest notifications, under the bell. Opening it marks nothing as read. */
export function NotificationTray({ id, onClose }: NotificationTrayProps) {
  const { items, cursor, status, saveFailed, watchList, retry } = useNotifications();

  useEffect(() => watchList(), [watchList]);

  const none = cursor === null && items.length === 0;
  const failed = status === "error" || status === "retrying";

  return (
    <section
      id={id}
      aria-label={notificationsHeading}
      className={`${trayClass} absolute top-16 right-3 left-3 z-20 md:top-17 md:right-6 md:left-auto md:w-100`}
    >
      <div className="flex min-h-15 items-center justify-between gap-2 py-2 pr-2 pl-5">
        <h2 className={cardHeadingClass}>{notificationsHeading}</h2>
        {items.length > 0 ? <MarkAllReadButton /> : null}
      </div>
      <div className="max-h-108 overflow-y-auto px-2 pb-2">
        {saveFailed ? (
          <div className="px-3 pb-2">
            <ErrorLine message={notificationsSaveError} />
          </div>
        ) : null}
        {items.length > 0 ? (
          <ul>
            {items.slice(0, trayItems).map((n) => (
              <li key={n.id}>
                <NotificationItem notification={n} onOpened={onClose} />
              </li>
            ))}
          </ul>
        ) : null}
        {/* Always present, so screen readers announce what appears in it. */}
        <div role="status" className="text-muted">
          {status === "loading" ? <p className="px-3 pt-1 pb-3">{feedLoadingLabel}</p> : null}
          {status === "rateLimited" ? (
            <p className="px-3 pt-1 pb-3">{notificationsRateLimited}</p>
          ) : null}
          {none ? <p className="px-3 pt-1 pb-3">{notificationsEmpty}</p> : null}
        </div>
        {failed ? (
          <div className="flex flex-col items-start gap-3 px-3 pt-1 pb-3">
            <ErrorLine message={notificationsLoadError} />
            <button
              type="button"
              // Not disabled, so it keeps the keyboard focus while it works.
              aria-disabled={status === "retrying"}
              onClick={retry}
              className={primaryButtonClass}
            >
              {retryLabel}
            </button>
          </div>
        ) : null}
      </div>
      {none ? null : (
        <div className="border-t border-border p-2">
          <Link
            href="/notifications"
            onClick={onClose}
            className={`${textButtonClass} flex items-center justify-center`}
          >
            {seeAllNotificationsLabel}
          </Link>
        </div>
      )}
    </section>
  );
}

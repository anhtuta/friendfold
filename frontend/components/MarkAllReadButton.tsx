"use client";

import { markAllReadLabel } from "@/lib/copy";
import { textButtonClass } from "@/lib/styles";

import { useNotifications } from "./NotificationsProvider";

export function MarkAllReadButton() {
  const { unreadCount, items, markAllRead } = useNotifications();
  const noneUnread = !unreadCount && items.every((n) => n.readAt !== null);
  return (
    <button
      type="button"
      // Not disabled, so it keeps the keyboard focus after it is used.
      aria-disabled={noneUnread}
      onClick={() => {
        if (!noneUnread) {
          markAllRead();
        }
      }}
      className={textButtonClass}
    >
      {markAllReadLabel}
    </button>
  );
}

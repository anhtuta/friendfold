"use client";

import Link from "next/link";

import type { Notification } from "@/lib/api/client";
import { unreadPrefix } from "@/lib/copy";
import { notificationHref, notificationText } from "@/lib/notifications";

import { Avatar } from "./Avatar";
import { NotificationIcon } from "./NotificationIcon";
import { useNotifications } from "./NotificationsProvider";
import { PostTime } from "./PostTime";

type NotificationItemProps = {
  notification: Notification;
  /** It was opened in this tab. It is already being marked as read. */
  onOpened?: () => void;
};

/** One notification. The whole row is a link to what it is about. */
export function NotificationItem({ notification, onOpened }: NotificationItemProps) {
  const { open } = useNotifications();
  const { type, actor, readAt, updatedAt } = notification;
  const { who, action } = notificationText(notification);
  const unread = readAt === null;
  const iconColor = type === "post_like" ? "bg-like-surface text-like" : "bg-raised text-foreground";

  return (
    <Link
      href={notificationHref(notification)}
      onClick={() => {
        open(notification);
        onOpened?.();
      }}
      // The middle button opens a new tab without a click event.
      onAuxClick={(e) => {
        if (e.button === 1) {
          open(notification);
        }
      }}
      className="flex items-center gap-3.5 rounded-2xl px-3 py-2.5 hover:bg-raised"
    >
      {/* The text names the person, so the picture is not read out. */}
      {actor ? (
        <span aria-hidden="true" className="relative flex-none">
          <Avatar
            userId={actor.id}
            displayName={actor.displayName}
            src={actor.avatarUrl}
            size="md"
          />
          <span
            className={`absolute -right-1.75 -bottom-1.5 flex h-5.5 w-5.5 items-center justify-center rounded-full shadow-[0_0_0_2px_var(--color-surface)] ${iconColor}`}
          >
            <NotificationIcon type={type} className="h-3.25 w-3.25 stroke-2" />
          </span>
        </span>
      ) : (
        <span
          aria-hidden="true"
          className={`flex h-12 w-12 flex-none items-center justify-center rounded-full ${iconColor}`}
        >
          <NotificationIcon type={type} className="h-6 w-6 stroke-[1.75]" />
        </span>
      )}
      <span className="min-w-0 flex-1">
        {unread ? <span className="sr-only">{unreadPrefix} </span> : null}
        <span
          className={`block text-[15px] leading-[22px] wrap-anywhere ${
            unread ? "font-semibold text-foreground" : "text-muted"
          }`}
        >
          <span className="font-bold text-foreground">{who}</span> {action}
        </span>
        <span className="mt-0.5 block text-sm text-subtle">
          <PostTime iso={updatedAt} />
        </span>
      </span>
      {unread ? (
        <span aria-hidden="true" className="h-3 w-3 flex-none rounded-full bg-link" />
      ) : null}
    </Link>
  );
}

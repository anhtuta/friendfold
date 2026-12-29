"use client";

import { useId } from "react";

import { bellName, unreadBadge } from "@/lib/copy";
import { badgeClass } from "@/lib/styles";
import { useDropdown } from "@/lib/useDropdown";

import { NotificationTray } from "./NotificationTray";
import { useNotifications } from "./NotificationsProvider";

/**
 * The bell with the unread count, and the tray it opens. The tray is placed in
 * the nearest positioned element, which is the row of the site header.
 */
export function NotificationBell() {
  const id = useId();
  const { unreadCount, announcement } = useNotifications();
  const { open, setOpen, root, toggle, closeAndRefocus, onKeyDown, onBlur } = useDropdown();
  const count = unreadCount ?? 0;

  return (
    <div ref={root} onKeyDown={onKeyDown} onBlur={onBlur}>
      <button
        ref={toggle}
        type="button"
        aria-label={bellName(count)}
        aria-expanded={open}
        aria-controls={open ? id : undefined}
        onClick={() => {
          setOpen((v) => !v);
        }}
        className={`relative flex h-11 w-11 flex-none cursor-pointer items-center justify-center rounded-full text-foreground hover:bg-raised ${
          open ? "bg-raised" : ""
        }`}
      >
        <svg
          aria-hidden="true"
          viewBox="0 0 20 20"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.75"
          strokeLinecap="round"
          strokeLinejoin="round"
          className="h-6 w-6 flex-none"
        >
          <path d="M5 8.4a5 5 0 0 1 10 0c0 4.3 1.8 5.6 1.8 5.6H3.2S5 12.7 5 8.4M8.3 16.6a1.9 1.9 0 0 0 3.4 0" />
        </svg>
        {count > 0 ? (
          <span aria-hidden="true" className={`${badgeClass} absolute -top-1 left-6.25`}>
            {unreadBadge(count)}
          </span>
        ) : null}
      </button>
      <p role="status" className="sr-only">
        {announcement}
      </p>
      {open ? <NotificationTray id={id} onClose={closeAndRefocus} /> : null}
    </div>
  );
}

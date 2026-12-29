import type { Notification } from "@/lib/api/client";

type NotificationIconProps = {
  type: Notification["type"];
  /** Tailwind classes for the size and stroke. */
  className: string;
};

const person =
  "M10 3.2a3.4 3.4 0 1 0 0 6.8a3.4 3.4 0 1 0 0-6.8M3.6 17c0-3.3 2.8-5.4 6.4-5.4s6.4 2.1 6.4 5.4";
const heart =
  "M10 17S2.5 12.6 2.5 7.4A3.9 3.9 0 0 1 10 5.8a3.9 3.9 0 0 1 7.5 1.6C17.5 12.6 10 17 10 17Z";
const bubble =
  "M4.5 3.5h11a2 2 0 0 1 2 2v6a2 2 0 0 1-2 2H10l-4 3.5v-3.5H4.5a2 2 0 0 1-2-2v-6a2 2 0 0 1 2-2Z";

const paths = {
  friend_request: person,
  friend_accept: person,
  post_like: heart,
  post_comment: bubble,
  comment_reply: bubble,
} as const;

/** A person, a heart or a speech bubble. */
export function NotificationIcon({ type, className }: NotificationIconProps) {
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 20 20"
      fill="none"
      stroke="currentColor"
      strokeLinecap="round"
      strokeLinejoin="round"
      className={`flex-none ${className}`}
    >
      <path d={paths[type]} />
    </svg>
  );
}

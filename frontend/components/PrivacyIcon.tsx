import type { PostPrivacy } from "@/lib/api/client";
import { postPrivacyLabels } from "@/lib/copy";

type PrivacyIconProps = {
  privacy: PostPrivacy;
};

const paths: Record<PostPrivacy, string> = {
  // Globe
  public:
    "M10 2a8 8 0 1 0 0 16 8 8 0 0 0 0-16Zm5.9 7h-2.4a12 12 0 0 0-1-4.6A6 6 0 0 1 15.9 9ZM10 4.1c.7 1 1.3 2.8 1.5 4.9h-3c.2-2.1.8-3.9 1.5-4.9ZM4.1 11h2.4c.1 1.7.4 3.3 1 4.6A6 6 0 0 1 4.1 11Zm2.4-2H4.1a6 6 0 0 1 3.4-4.6c-.6 1.3-.9 2.9-1 4.6ZM10 15.9c-.7-1-1.3-2.8-1.5-4.9h3c-.2 2.1-.8 3.9-1.5 4.9Zm2.5-.3c.6-1.3.9-2.9 1-4.6h2.4a6 6 0 0 1-3.4 4.6Z",
  // Two people
  friends:
    "M7 9a3 3 0 1 0 0-6 3 3 0 0 0 0 6Zm7 0a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5ZM1 16c0-2.8 2.7-5 6-5s6 2.2 6 5v1H1v-1Zm13.5 1v-1c0-1.6-.6-3-1.7-4.1.4-.1.8-.1 1.2-.1 2.8 0 5 1.8 5 4.2v1h-4.5Z",
  // Padlock
  onlyMe:
    "M6 8V6a4 4 0 1 1 8 0v2h1a1 1 0 0 1 1 1v8a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V9a1 1 0 0 1 1-1h1Zm2 0h4V6a2 2 0 1 0-4 0v2Z",
};

/** A small icon naming who can see a post. */
export function PrivacyIcon({ privacy }: PrivacyIconProps) {
  return (
    <svg
      role="img"
      aria-label={postPrivacyLabels[privacy]}
      viewBox="0 0 20 20"
      className="h-3.5 w-3.5 fill-current"
    >
      <title>{postPrivacyLabels[privacy]}</title>
      <path fillRule="evenodd" d={paths[privacy]} />
    </svg>
  );
}

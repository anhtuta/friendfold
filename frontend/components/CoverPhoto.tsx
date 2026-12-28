import { personPaper } from "@/lib/personPaper";

type CoverPhotoProps = {
  /** Decides the color when there is no photo. */
  userId: string;
  displayName: string;
  src: string | null;
  /** Sets the height, and rounds the corners where needed. */
  className?: string;
};

export function CoverPhoto({ userId, displayName, src, className = "h-48" }: CoverPhotoProps) {
  if (src) {
    return (
      // User-controlled URL after server transcode; next/image remote allowlist is later.
      // eslint-disable-next-line @next/next/no-img-element
      <img
        src={src}
        alt={`${displayName}'s cover photo`}
        className={`${className} w-full object-cover`}
      />
    );
  }
  return (
    <div
      data-paper={personPaper(userId)}
      className={`${className} paper-pleated w-full`}
      aria-hidden="true"
    />
  );
}

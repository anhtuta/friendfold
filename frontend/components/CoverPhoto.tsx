import { personPaper } from "@/lib/personPaper";

type CoverPhotoProps = {
  /** Decides the color when there is no photo. */
  userId: string;
  displayName: string;
  src: string | null;
};

export function CoverPhoto({ userId, displayName, src }: CoverPhotoProps) {
  if (src) {
    return (
      // User-controlled URL after server transcode; next/image remote allowlist is later.
      // eslint-disable-next-line @next/next/no-img-element
      <img
        src={src}
        alt={`${displayName}'s cover photo`}
        className="h-48 w-full object-cover"
      />
    );
  }
  return (
    <div
      data-paper={personPaper(userId)}
      className="paper-pleated h-48 w-full"
      aria-hidden="true"
    />
  );
}

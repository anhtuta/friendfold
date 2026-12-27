import { displayInitials } from "@/lib/displayInitials";
import { personPaper } from "@/lib/personPaper";

type AvatarProps = {
  /** Decides the color when there is no photo. */
  userId: string;
  displayName: string;
  src: string | null;
  size: "2xs" | "xs" | "sm" | "md" | "row" | "lg" | "card" | "xl";
};

const sizeClass = {
  // Beside a reply.
  "2xs": "h-9 w-9 text-sm",
  // In the header.
  xs: "h-10 w-10 text-[15px]",
  sm: "h-10.5 w-10.5 text-base",
  md: "h-12 w-12 text-lg",
  // In a list of people that is the whole page.
  row: "h-14 w-14 text-[21px]",
  lg: "h-20 w-20 text-3xl",
  // On the Home profile card, over the edge of the cover.
  card: "h-20 w-20 border-5 border-surface text-3xl",
  // On a profile, over the edge of the cover.
  xl: "h-37 w-37 border-8 border-background text-[56px]",
} as const;

export function Avatar({ userId, displayName, src, size }: AvatarProps) {
  const box = `flex-none overflow-hidden rounded-full ${sizeClass[size]}`;
  if (src) {
    return (
      // User-controlled URL after server transcode; next/image remote allowlist is later.
      // eslint-disable-next-line @next/next/no-img-element
      <img
        src={src}
        alt={displayName}
        className={`${box} bg-surface object-cover ${size === "xl" || size === "card" ? "" : "border border-border"}`}
      />
    );
  }
  return (
    <div
      role="img"
      aria-label={displayName}
      data-paper={personPaper(userId)}
      className={`${box} paper-folded flex items-center justify-center font-heading leading-none font-extrabold text-on-accent`}
    >
      {displayInitials(displayName)}
    </div>
  );
}

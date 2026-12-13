"use client";

import { useRef, useState } from "react";

import type { PostPhoto } from "@/lib/api/client";
import { morePhotosLabel, openPhotoLabel } from "@/lib/copy";

import { PhotoViewer } from "./PhotoViewer";

type PostPhotosProps = {
  photos: PostPhoto[];
  /** The post's text, or "Photo by {name}" when it has none. */
  alt: string;
};

/** Photos shown in the grid; the rest are behind "+N" on the last one. */
const gridMax = 4;

const tileClass =
  "relative block overflow-hidden rounded-md bg-background focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent";

/** A post's photo grid. Each photo opens a larger view. */
export function PostPhotos({ photos, alt }: PostPhotosProps) {
  const [open, setOpen] = useState<number | null>(null);
  const tiles = useRef<(HTMLButtonElement | null)[]>([]);
  if (photos.length === 0) {
    return null;
  }
  const shown = photos.slice(0, gridMax);
  const hidden = photos.length - shown.length;
  const single = photos.length === 1;

  function close() {
    const from = open ?? 0;
    setOpen(null);
    // Return focus to the photo that was open, or the last tile if it is hidden.
    tiles.current[Math.min(from, shown.length - 1)]?.focus();
  }

  return (
    <>
      <div className={`mt-3 grid gap-1 ${single ? "grid-cols-1" : "grid-cols-2"}`}>
        {shown.map((photo, i) => {
          const wide = photos.length === 3 && i === 0;
          const more = hidden > 0 && i === shown.length - 1;
          return (
            <button
              key={photo.id}
              ref={(el) => {
                tiles.current[i] = el;
              }}
              type="button"
              aria-label={openPhotoLabel(i + 1, photos.length)}
              onClick={() => {
                setOpen(i);
              }}
              className={`${tileClass} ${wide ? "col-span-2 aspect-[2/1]" : single ? "" : "aspect-square"}`}
            >
              {/* Server-transcoded photo; next/image remote allowlist is later. */}
              {/* eslint-disable-next-line @next/next/no-img-element */}
              <img
                src={photo.feed.url}
                alt={alt}
                width={photo.feed.width}
                height={photo.feed.height}
                loading="lazy"
                className={
                  single ? "max-h-[32rem] w-full object-cover" : "h-full w-full object-cover"
                }
              />
              {more ? (
                <span
                  aria-hidden="true"
                  className="absolute inset-0 flex items-center justify-center bg-black/60 text-2xl font-semibold text-white"
                >
                  {morePhotosLabel(hidden)}
                </span>
              ) : null}
            </button>
          );
        })}
      </div>
      {open !== null ? (
        <PhotoViewer
          photos={photos}
          index={open}
          alt={alt}
          onIndexChange={setOpen}
          onClose={close}
        />
      ) : null}
    </>
  );
}

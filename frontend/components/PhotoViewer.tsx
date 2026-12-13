"use client";

import { useEffect, useRef, type KeyboardEvent } from "react";

import type { PostPhoto } from "@/lib/api/client";
import {
  closePhotoLabel,
  nextPhotoLabel,
  photoViewerLabel,
  previousPhotoLabel,
} from "@/lib/copy";

type PhotoViewerProps = {
  photos: PostPhoto[];
  index: number;
  alt: string;
  onIndexChange: (index: number) => void;
  onClose: () => void;
};

const viewerButtonClass =
  "rounded-md border border-border bg-surface px-3 py-1.5 text-sm font-medium text-foreground hover:bg-background focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:opacity-40";

/**
 * A larger view of one photo. Escape closes it, the arrow keys move between
 * photos, and Tab stays inside until it closes.
 */
export function PhotoViewer({ photos, index, alt, onIndexChange, onClose }: PhotoViewerProps) {
  const dialog = useRef<HTMLDivElement>(null);
  const closeButton = useRef<HTMLButtonElement>(null);
  const photo = photos[index];
  const total = photos.length;

  useEffect(() => {
    closeButton.current?.focus();
  }, []);

  if (!photo) {
    return null;
  }

  function onKeyDown(e: KeyboardEvent<HTMLDivElement>) {
    if (e.key === "Escape") {
      e.preventDefault();
      onClose();
    } else if (e.key === "ArrowLeft" && index > 0) {
      e.preventDefault();
      onIndexChange(index - 1);
    } else if (e.key === "ArrowRight" && index < total - 1) {
      e.preventDefault();
      onIndexChange(index + 1);
    } else if (e.key === "Tab") {
      const focusable = Array.from(
        dialog.current?.querySelectorAll<HTMLButtonElement>("button:not([disabled])") ?? [],
      );
      const first = focusable[0];
      const last = focusable[focusable.length - 1];
      if (!first || !last) {
        return;
      }
      if (e.shiftKey && document.activeElement === first) {
        e.preventDefault();
        last.focus();
      } else if (!e.shiftKey && document.activeElement === last) {
        e.preventDefault();
        first.focus();
      }
    }
  }

  return (
    <div
      ref={dialog}
      role="dialog"
      aria-modal="true"
      aria-label={photoViewerLabel(index + 1, total)}
      onKeyDown={onKeyDown}
      onClick={(e) => {
        if (e.target === e.currentTarget) {
          onClose();
        }
      }}
      className="fixed inset-0 z-50 flex flex-col items-center justify-center gap-3 bg-black/90 p-4"
    >
      {/* Server-transcoded photo; next/image remote allowlist is later. */}
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img
        src={photo.full.url}
        alt={alt}
        width={photo.full.width}
        height={photo.full.height}
        className="max-h-[80vh] w-auto max-w-full object-contain"
      />
      <div className="flex items-center gap-3">
        {total > 1 ? (
          <button
            type="button"
            disabled={index === 0}
            onClick={() => {
              onIndexChange(index - 1);
            }}
            className={viewerButtonClass}
          >
            <span aria-hidden="true">← </span>
            {previousPhotoLabel}
          </button>
        ) : null}
        {total > 1 ? (
          <p className="text-sm text-muted" aria-hidden="true">
            {index + 1} / {total}
          </p>
        ) : null}
        {total > 1 ? (
          <button
            type="button"
            disabled={index === total - 1}
            onClick={() => {
              onIndexChange(index + 1);
            }}
            className={viewerButtonClass}
          >
            {nextPhotoLabel}
            <span aria-hidden="true"> →</span>
          </button>
        ) : null}
        <button ref={closeButton} type="button" onClick={onClose} className={viewerButtonClass}>
          {closePhotoLabel}
        </button>
      </div>
    </div>
  );
}

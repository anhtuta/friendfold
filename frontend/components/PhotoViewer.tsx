"use client";

import { useEffect, useRef, type KeyboardEvent } from "react";

import type { PostPhoto } from "@/lib/api/client";
import {
  closePhotoLabel,
  nextPhotoLabel,
  photoViewerLabel,
  previousPhotoLabel,
} from "@/lib/copy";
import { primaryButtonClass, quietButtonClass } from "@/lib/styles";

type PhotoViewerProps = {
  photos: PostPhoto[];
  index: number;
  alt: string;
  onIndexChange: (index: number) => void;
  onClose: () => void;
};

/**
 * A larger view of one photo, dark in both themes. Escape closes it, the arrow keys move between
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
      className="theme-dark fixed inset-0 z-50 flex flex-col items-center justify-center gap-6 bg-[#04060e]/94 p-6 text-foreground"
    >
      {/* Server-transcoded photo; next/image remote allowlist is later. */}
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img
        src={photo.full.url}
        alt={alt}
        width={photo.full.width}
        height={photo.full.height}
        className="max-h-[78vh] min-h-0 w-auto max-w-full rounded-3xl object-contain"
      />
      <div className="flex flex-wrap items-center justify-center gap-3">
        {total > 1 ? (
          <button
            type="button"
            disabled={index === 0}
            onClick={() => {
              onIndexChange(index - 1);
            }}
            className={primaryButtonClass}
          >
            <Chevron d="M12.5 4.5 7 10l5.5 5.5" />
            {previousPhotoLabel}
          </button>
        ) : null}
        {total > 1 ? (
          <p className="min-w-14 text-center font-heading text-xl font-bold" aria-hidden="true">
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
            className={primaryButtonClass}
          >
            {nextPhotoLabel}
            <Chevron d="M7.5 4.5 13 10l-5.5 5.5" />
          </button>
        ) : null}
        <button ref={closeButton} type="button" onClick={onClose} className={quietButtonClass}>
          {closePhotoLabel}
        </button>
      </div>
    </div>
  );
}

function Chevron({ d }: { d: string }) {
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 20 20"
      className="h-5 w-5 flex-none fill-none stroke-current stroke-[1.75]"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d={d} />
    </svg>
  );
}

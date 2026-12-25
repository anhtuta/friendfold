"use client";

import {
  draftPhotoAlt,
  photoFailedLabel,
  photoFailedMessage,
  photoUploadingLabel,
  removePhotoLabel,
  retryPhotoAriaLabel,
  retryPhotoLabel,
} from "@/lib/copy";
import type { DraftPhoto } from "@/lib/usePhotoDrafts";

type DraftPhotosProps = {
  drafts: DraftPhoto[];
  onRemove: (draft: DraftPhoto) => void;
  onRetry: (draft: DraftPhoto) => void;
  disabled?: boolean;
};

const tileButtonClass =
  "rounded bg-background/90 px-1.5 py-0.5 text-xs font-medium text-foreground hover:bg-background focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent disabled:opacity-60";

/** Thumbnails of the photos in a draft post, with upload status. */
export function DraftPhotos({ drafts, onRemove, onRetry, disabled = false }: DraftPhotosProps) {
  if (drafts.length === 0) {
    return null;
  }
  const failures = drafts.flatMap((d, i) =>
    d.status === "failed" && d.error ? [photoFailedMessage(i + 1, d.error)] : [],
  );
  return (
    <div className="mt-3">
      <ul className="flex flex-wrap gap-2">
        {drafts.map((d, i) => {
          const n = i + 1;
          const src = d.photo?.feed.url ?? d.previewUrl;
          const uploading = d.status === "queued" || d.status === "uploading";
          return (
            <li
              key={d.key}
              className="relative h-24 w-24 overflow-hidden rounded-md border border-border bg-background"
            >
              {src ? (
                // Local preview or a server-transcoded photo; next/image remote allowlist is later.
                // eslint-disable-next-line @next/next/no-img-element
                <img
                  src={src}
                  alt={draftPhotoAlt(n)}
                  className={`h-full w-full object-cover ${uploading || d.status === "failed" ? "opacity-50" : ""}`}
                />
              ) : null}
              {uploading ? (
                <span
                  role="status"
                  className="absolute inset-x-0 bottom-0 bg-background/80 px-1 py-0.5 text-center text-xs text-foreground"
                >
                  {photoUploadingLabel}
                </span>
              ) : null}
              {d.status === "failed" ? (
                <span className="absolute inset-x-0 top-0 bg-background/80 px-1 py-0.5 text-center text-xs font-medium text-danger">
                  {photoFailedLabel}
                </span>
              ) : null}
              <div className="absolute inset-x-1 bottom-1 flex justify-between gap-1">
                {d.status === "failed" && d.retryable ? (
                  <button
                    type="button"
                    aria-label={retryPhotoAriaLabel(n)}
                    disabled={disabled}
                    onClick={() => {
                      onRetry(d);
                    }}
                    className={tileButtonClass}
                  >
                    {retryPhotoLabel}
                  </button>
                ) : (
                  <span />
                )}
                {uploading ? null : (
                  <button
                    type="button"
                    aria-label={removePhotoLabel(n)}
                    disabled={disabled}
                    onClick={() => {
                      onRemove(d);
                    }}
                    className={tileButtonClass}
                  >
                    <span aria-hidden="true">×</span>
                  </button>
                )}
              </div>
            </li>
          );
        })}
      </ul>
      {failures.length > 0 ? (
        <div role="alert" className="mt-2 space-y-1 text-sm text-danger">
          {failures.map((msg) => (
            <p key={msg}>{msg}</p>
          ))}
        </div>
      ) : null}
    </div>
  );
}

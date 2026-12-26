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
import { errorTextClass, photoButtonClass, photoRetryButtonClass } from "@/lib/styles";
import type { DraftPhoto } from "@/lib/usePhotoDrafts";

type DraftPhotosProps = {
  drafts: DraftPhoto[];
  onRemove: (draft: DraftPhoto) => void;
  onRetry: (draft: DraftPhoto) => void;
  disabled?: boolean;
};

/** Darkens the photo and says what is happening to it. */
const shadeClass =
  "absolute inset-0 bg-background/74 pt-2.5 text-center text-sm font-semibold";

/** Thumbnails of the photos in a draft post, with upload status. */
export function DraftPhotos({ drafts, onRemove, onRetry, disabled = false }: DraftPhotosProps) {
  if (drafts.length === 0) {
    return null;
  }
  const failures = drafts.flatMap((d, i) =>
    d.status === "failed" && d.error ? [photoFailedMessage(i + 1, d.error)] : [],
  );
  return (
    <div className="mt-4">
      <ul className="flex flex-wrap gap-2">
        {drafts.map((d, i) => {
          const n = i + 1;
          const src = d.photo?.feed.url ?? d.previewUrl;
          const uploading = d.status === "queued" || d.status === "uploading";
          return (
            <li
              key={d.key}
              className="theme-dark relative h-26 w-26 overflow-hidden rounded-[14px] bg-background"
            >
              {src ? (
                // Local preview or a server-transcoded photo; next/image remote allowlist is later.
                // eslint-disable-next-line @next/next/no-img-element
                <img
                  src={src}
                  alt={draftPhotoAlt(n)}
                  className="h-full w-full object-cover"
                />
              ) : null}
              {uploading ? (
                <span
                  role="status"
                  className={`${shadeClass} text-foreground`}
                >
                  {photoUploadingLabel}
                </span>
              ) : null}
              {d.status === "failed" ? (
                <span className={`${shadeClass} text-danger`}>
                  {photoFailedLabel}
                </span>
              ) : null}
              <div className="absolute inset-x-1.5 bottom-1.5 flex justify-end gap-1">
                {d.status === "failed" && d.retryable ? (
                  <button
                    type="button"
                    aria-label={retryPhotoAriaLabel(n)}
                    disabled={disabled}
                    onClick={() => {
                      onRetry(d);
                    }}
                    className={photoRetryButtonClass}
                  >
                    {retryPhotoLabel}
                  </button>
                ) : null}
                {uploading ? null : (
                  <button
                    type="button"
                    aria-label={removePhotoLabel(n)}
                    disabled={disabled}
                    onClick={() => {
                      onRemove(d);
                    }}
                    className={photoButtonClass}
                  >
                    <svg
                      aria-hidden="true"
                      viewBox="0 0 20 20"
                      className="h-4 w-4 fill-none stroke-current stroke-[1.75]"
                      strokeLinecap="round"
                    >
                      <path d="m5 5 10 10M15 5 5 15" />
                    </svg>
                  </button>
                )}
              </div>
            </li>
          );
        })}
      </ul>
      {failures.length > 0 ? (
        <div role="alert" className={`${errorTextClass} mt-3 space-y-1`}>
          {failures.map((msg) => (
            <p key={msg}>{msg}</p>
          ))}
        </div>
      ) : null}
    </div>
  );
}

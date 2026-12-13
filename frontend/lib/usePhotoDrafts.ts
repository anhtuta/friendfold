"use client";

import { useCallback, useEffect, useRef, useState } from "react";

import {
  ApiError,
  deletePostMedia,
  uploadPostMedia,
  type PostPhoto,
} from "@/lib/api/client";
import { genericAuthError, photoTooLarge, photoTypeRejected, postPhotoLimit } from "@/lib/copy";

/** Most photos one post can have, as the API allows. */
export const maxPostPhotos = 10;

/** Largest photo the API accepts, in bytes. */
export const maxPostPhotoBytes = 10 * 1024 * 1024;

export const postPhotoTypes = ["image/jpeg", "image/png", "image/webp"];

export type DraftPhoto = {
  key: string;
  file: File;
  /** Local preview; null where object URLs are not available. */
  previewUrl: string | null;
  status: "queued" | "uploading" | "done" | "failed";
  photo: PostPhoto | null;
  error: string | null;
  /** False when uploading the same file again cannot work (wrong type, too large). */
  retryable: boolean;
};

const finalCodes = new Set(["invalid_image", "payload_too_large", "validation_error"]);

/**
 * Photos chosen for a post that is not written yet. Uploads run one at a
 * time, in order. A failed upload can be retried without touching the rest.
 */
export function usePhotoDrafts() {
  const [drafts, setDrafts] = useState<DraftPhoto[]>([]);
  const chain = useRef<Promise<void>>(Promise.resolve());
  const removed = useRef(new Set<string>());
  const previews = useRef(new Set<string>());
  const seq = useRef(0);

  useEffect(() => {
    const urls = previews.current;
    return () => {
      urls.forEach((url) => {
        URL.revokeObjectURL(url);
      });
    };
  }, []);

  const update = useCallback((key: string, patch: Partial<DraftPhoto>) => {
    setDrafts((list) => list.map((d) => (d.key === key ? { ...d, ...patch } : d)));
  }, []);

  const enqueue = useCallback(
    (draft: DraftPhoto) => {
      chain.current = chain.current.then(async () => {
        if (removed.current.has(draft.key)) {
          return;
        }
        update(draft.key, { status: "uploading", error: null });
        try {
          const photo = await uploadPostMedia(draft.file);
          update(draft.key, { status: "done", photo });
        } catch (err) {
          const code = err instanceof ApiError ? err.code : null;
          update(draft.key, {
            status: "failed",
            error: err instanceof Error ? err.message : genericAuthError,
            retryable: code === null || !finalCodes.has(code),
          });
        }
      });
    },
    [update],
  );

  /** Adds files in order. Returns a message for any that were not added. */
  function add(files: File[]): string | null {
    let message: string | null = null;
    const room = maxPostPhotos - drafts.length;
    if (files.length > room) {
      message = postPhotoLimit;
    }
    const added: DraftPhoto[] = [];
    for (const file of files.slice(0, Math.max(room, 0))) {
      if (!postPhotoTypes.includes(file.type)) {
        message = photoTypeRejected;
        continue;
      }
      if (file.size > maxPostPhotoBytes) {
        message = photoTooLarge;
        continue;
      }
      seq.current += 1;
      const previewUrl =
        typeof URL.createObjectURL === "function" ? URL.createObjectURL(file) : null;
      if (previewUrl) {
        previews.current.add(previewUrl);
      }
      added.push({
        key: `photo-${seq.current}`,
        file,
        previewUrl,
        status: "queued",
        photo: null,
        error: null,
        retryable: true,
      });
    }
    if (added.length > 0) {
      setDrafts((list) => [...list, ...added]);
      added.forEach(enqueue);
    }
    return message;
  }

  function release(draft: DraftPhoto) {
    if (draft.previewUrl) {
      URL.revokeObjectURL(draft.previewUrl);
      previews.current.delete(draft.previewUrl);
    }
  }

  /** Drops a photo from the draft, and from the server once uploaded. */
  function remove(draft: DraftPhoto) {
    removed.current.add(draft.key);
    release(draft);
    setDrafts((list) => list.filter((d) => d.key !== draft.key));
    if (draft.photo) {
      // Best effort: an unposted photo also stops counting after 24 hours.
      deletePostMedia(draft.photo.id).catch(() => undefined);
    }
  }

  function retry(draft: DraftPhoto) {
    update(draft.key, { status: "queued", error: null });
    enqueue(draft);
  }

  /** Forgets every photo after they were posted. */
  function clear() {
    drafts.forEach(release);
    setDrafts([]);
  }

  const busy = drafts.some((d) => d.status === "queued" || d.status === "uploading");
  const failed = drafts.some((d) => d.status === "failed");
  const mediaIds = drafts.flatMap((d) => (d.photo ? [d.photo.id] : []));

  return { drafts, add, remove, retry, clear, busy, failed, mediaIds };
}

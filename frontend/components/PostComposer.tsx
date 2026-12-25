"use client";

import { useId, useState } from "react";

import { createPost, type Post, type PostPrivacy } from "@/lib/api/client";
import {
  addPhotosLabel,
  composerLabel,
  composerPlaceholder,
  genericAuthError,
  photosPendingHint,
  postPhotoHint,
  postSubmitLabel,
  postSubmittingLabel,
} from "@/lib/copy";
import { fieldClass, primaryButtonClass } from "@/lib/postStyles";
import { maxPostPhotos, postPhotoTypes, usePhotoDrafts } from "@/lib/usePhotoDrafts";

import { DraftPhotos } from "./DraftPhotos";
import { PrivacySelect } from "./PrivacySelect";

type PostComposerProps = {
  onCreated: (post: Post) => void;
};

const photoPickerClass =
  "rounded-md border border-border bg-surface px-3 py-1.5 text-sm font-medium text-foreground hover:bg-background";

/** Maximum post length in characters, as the API counts them (code points). */
export const maxPostLength = 5000;

export function PostComposer({ onCreated }: PostComposerProps) {
  const id = useId();
  const [body, setBody] = useState("");
  const [privacy, setPrivacy] = useState<PostPrivacy>("friends");
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [pickError, setPickError] = useState<string | null>(null);
  const photos = usePhotoDrafts();
  const empty = body.trim() === "" && photos.mediaIds.length === 0;
  const waiting = photos.busy || photos.failed;
  const blocked = empty || pending || waiting;

  async function submit() {
    setPending(true);
    setError(null);
    try {
      const post = await createPost(
        photos.mediaIds.length > 0 ? { body, privacy, mediaIds: photos.mediaIds } : { body, privacy },
      );
      setBody("");
      setPickError(null);
      photos.clear();
      onCreated(post);
    } catch (err) {
      // Keep the text so nothing is lost.
      setError(err instanceof Error ? err.message : genericAuthError);
    } finally {
      setPending(false);
    }
  }

  return (
    <form
      className="rounded-lg border border-border bg-surface p-4"
      onSubmit={(e) => {
        e.preventDefault();
        if (!blocked) {
          void submit();
        }
      }}
    >
      <label htmlFor={`${id}-body`} className="sr-only">
        {composerLabel}
      </label>
      <textarea
        id={`${id}-body`}
        value={body}
        onChange={(e) => {
          setBody(e.target.value);
        }}
        placeholder={composerPlaceholder}
        rows={3}
        maxLength={maxPostLength * 2}
        disabled={pending}
        className={`${fieldClass} resize-y`}
      />
      <DraftPhotos
        drafts={photos.drafts}
        onRemove={photos.remove}
        onRetry={photos.retry}
        disabled={pending}
      />
      {photos.drafts.length > 0 ? (
        <p className="mt-2 text-xs text-subtle">
          {waiting && !empty ? photosPendingHint : postPhotoHint}
        </p>
      ) : null}
      {pickError ? (
        <p role="alert" className="mt-2 text-sm text-danger">
          {pickError}
        </p>
      ) : null}
      {error ? (
        <p role="alert" className="mt-2 text-sm text-danger">
          {error}
        </p>
      ) : null}
      <div className="mt-3 flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-3">
          <PrivacySelect
            id={`${id}-privacy`}
            value={privacy}
            onChange={setPrivacy}
            disabled={pending}
          />
          <input
            id={`${id}-photos`}
            type="file"
            accept={postPhotoTypes.join(",")}
            multiple
            disabled={pending || photos.drafts.length >= maxPostPhotos}
            className="peer sr-only"
            onChange={(e) => {
              const files = Array.from(e.target.files ?? []);
              e.target.value = "";
              setPickError(photos.add(files));
            }}
          />
          {/* The input is the real, focusable control; the label looks like a button. */}
          <label
            htmlFor={`${id}-photos`}
            className={`${photoPickerClass} cursor-pointer peer-focus-visible:outline peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-accent peer-disabled:cursor-not-allowed peer-disabled:opacity-60`}
          >
            {addPhotosLabel}
          </label>
        </div>
        <button type="submit" disabled={blocked} className={primaryButtonClass}>
          {pending ? postSubmittingLabel : postSubmitLabel}
        </button>
      </div>
    </form>
  );
}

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
import {
  cardClass,
  errorTextClass,
  fieldClass,
  primaryButtonClass,
  secondaryButtonClass,
} from "@/lib/styles";
import { maxPostPhotos, postPhotoTypes, usePhotoDrafts } from "@/lib/usePhotoDrafts";

import { useAuth } from "./AuthProvider";
import { Avatar } from "./Avatar";
import { DraftPhotos } from "./DraftPhotos";
import { PrivacySelect } from "./PrivacySelect";

type PostComposerProps = {
  onCreated: (post: Post) => void;
};

/** Maximum post length in characters, as the API counts them (code points). */
export const maxPostLength = 5000;

export function PostComposer({ onCreated }: PostComposerProps) {
  const id = useId();
  const { user, profile } = useAuth();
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
      className={cardClass}
      onSubmit={(e) => {
        e.preventDefault();
        if (!blocked) {
          void submit();
        }
      }}
    >
      <div className="flex items-start gap-3">
        {user ? (
          <Avatar
            userId={user.id}
            displayName={user.displayName}
            src={profile?.avatarUrl ?? null}
            size="md"
          />
        ) : null}
        <div className="min-w-0 flex-1">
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
        </div>
      </div>
      <DraftPhotos
        drafts={photos.drafts}
        onRemove={photos.remove}
        onRetry={photos.retry}
        disabled={pending}
      />
      {photos.drafts.length > 0 ? (
        <p className="mt-2.5 text-sm text-muted">
          {waiting && !empty ? photosPendingHint : postPhotoHint}
        </p>
      ) : null}
      {pickError ? (
        <p role="alert" className={`${errorTextClass} mt-2`}>
          {pickError}
        </p>
      ) : null}
      {error ? (
        <p role="alert" className={`${errorTextClass} mt-2`}>
          {error}
        </p>
      ) : null}
      <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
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
            className={`${secondaryButtonClass} peer-focus-visible:outline-3 peer-focus-visible:outline-offset-3 peer-focus-visible:outline-focus peer-disabled:cursor-not-allowed peer-disabled:border-dashed peer-disabled:border-border peer-disabled:bg-transparent peer-disabled:text-subtle`}
          >
            <svg
              aria-hidden="true"
              viewBox="0 0 20 20"
              className="h-5 w-5 flex-none fill-none stroke-current stroke-[1.75]"
              strokeLinecap="round"
              strokeLinejoin="round"
            >
              <rect x="2.5" y="3.5" width="15" height="13" rx="2.5" />
              <circle cx="7" cy="8" r="1.4" />
              <path d="m3 14.5 4.4-3.6 3 2.4 3-3 4 3.7" />
            </svg>
            {addPhotosLabel}
          </label>
        </div>
        <button type="submit" disabled={blocked} className={`${primaryButtonClass} ml-auto`}>
          {pending ? postSubmittingLabel : postSubmitLabel}
        </button>
      </div>
    </form>
  );
}

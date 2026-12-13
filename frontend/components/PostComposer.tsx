"use client";

import { useId, useState } from "react";

import { createPost, type Post, type PostPrivacy } from "@/lib/api/client";
import {
  composerLabel,
  composerPlaceholder,
  genericAuthError,
  postSubmitLabel,
  postSubmittingLabel,
} from "@/lib/copy";
import { fieldClass, primaryButtonClass } from "@/lib/postStyles";

import { PrivacySelect } from "./PrivacySelect";

type PostComposerProps = {
  onCreated: (post: Post) => void;
};

/** Maximum post length in characters, as the API counts them (code points). */
export const maxPostLength = 5000;

export function PostComposer({ onCreated }: PostComposerProps) {
  const id = useId();
  const [body, setBody] = useState("");
  const [privacy, setPrivacy] = useState<PostPrivacy>("friends");
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const empty = body.trim() === "";

  async function submit() {
    setPending(true);
    setError(null);
    try {
      const post = await createPost({ body, privacy });
      setBody("");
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
        if (!empty && !pending) {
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
      {error ? (
        <p role="alert" className="mt-2 text-sm text-danger">
          {error}
        </p>
      ) : null}
      <div className="mt-3 flex flex-wrap items-center justify-between gap-3">
        <PrivacySelect
          id={`${id}-privacy`}
          value={privacy}
          onChange={setPrivacy}
          disabled={pending}
        />
        <button type="submit" disabled={empty || pending} className={primaryButtonClass}>
          {pending ? postSubmittingLabel : postSubmitLabel}
        </button>
      </div>
    </form>
  );
}

"use client";

import { useId, useState } from "react";

import { updatePost, type Post, type PostPrivacy } from "@/lib/api/client";
import {
  cancelEditLabel,
  editPostTextLabel,
  genericAuthError,
  saveEditLabel,
} from "@/lib/copy";
import { errorTextClass, fieldClass, primaryButtonClass, quietButtonClass } from "@/lib/styles";

import { maxPostLength } from "./PostComposer";
import { PrivacySelect } from "./PrivacySelect";

type PostEditorProps = {
  post: Post;
  onSaved: (post: Post) => void;
  onCancel: () => void;
};

/** Edits a post's text and privacy in place. Sends only what changed. */
export function PostEditor({ post, onSaved, onCancel }: PostEditorProps) {
  const id = useId();
  const [body, setBody] = useState(post.body);
  const [privacy, setPrivacy] = useState<PostPrivacy>(post.privacy);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  // A photo post may have no text; a text post must keep some.
  const empty = body.trim() === "" && post.photos.length === 0;

  async function save() {
    const patch: { body?: string; privacy?: PostPrivacy } = {};
    if (body !== post.body) {
      patch.body = body;
    }
    if (privacy !== post.privacy) {
      patch.privacy = privacy;
    }
    if (patch.body === undefined && patch.privacy === undefined) {
      onCancel();
      return;
    }
    setPending(true);
    setError(null);
    try {
      onSaved(await updatePost(post.id, patch));
    } catch (err) {
      setError(err instanceof Error ? err.message : genericAuthError);
      setPending(false);
    }
  }

  return (
    <form
      className="mt-4"
      onSubmit={(e) => {
        e.preventDefault();
        if (!empty && !pending) {
          void save();
        }
      }}
    >
      <label htmlFor={`${id}-body`} className="sr-only">
        {editPostTextLabel}
      </label>
      <textarea
        id={`${id}-body`}
        value={body}
        onChange={(e) => {
          setBody(e.target.value);
        }}
        rows={3}
        maxLength={maxPostLength * 2}
        disabled={pending}
        className={`${fieldClass} resize-y`}
      />
      {error ? (
        <p role="alert" className={`${errorTextClass} mt-2`}>
          {error}
        </p>
      ) : null}
      <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
        <PrivacySelect id={`${id}-privacy`} value={privacy} onChange={setPrivacy} disabled={pending} />
        <div className="flex gap-2">
          <button type="button" className={quietButtonClass} onClick={onCancel} disabled={pending}>
            {cancelEditLabel}
          </button>
          <button type="submit" className={primaryButtonClass} disabled={empty || pending}>
            {saveEditLabel}
          </button>
        </div>
      </div>
    </form>
  );
}

"use client";

import { useId, useRef, useState } from "react";

import { ApiError } from "@/lib/api/client";
import {
  cancelEditLabel,
  commentGoneError,
  commentLengthLabel,
  genericAuthError,
} from "@/lib/copy";
import { errorTextClass, fieldClass, primaryButtonClass, quietButtonClass } from "@/lib/styles";

import { useAuth } from "./AuthProvider";

/** Maximum comment length in characters, as the API counts them (code points). */
export const maxCommentLength = 2000;

/** Show the counter this close to the limit. */
const counterFrom = maxCommentLength - 200;

type CommentFormProps = {
  /** The text box's name for screen readers. */
  label: string;
  placeholder?: string;
  initialBody?: string;
  submitLabel: string;
  pendingLabel: string;
  /** Saves the text. If it rejects, the text stays in the box. */
  onSubmit: (body: string) => Promise<void>;
  onCancel?: () => void;
  autoFocus?: boolean;
  /** Set inside a comment's bubble, where error text needs a darker ground. */
  inBubble?: boolean;
};

/** The text box for writing or editing a comment. It empties after saving. */
export function CommentForm({
  label,
  placeholder,
  initialBody = "",
  submitLabel,
  pendingLabel,
  onSubmit,
  onCancel,
  autoFocus,
  inBubble = false,
}: CommentFormProps) {
  const id = useId();
  const { refresh } = useAuth();
  const [body, setBody] = useState(initialBody);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const field = useRef<HTMLTextAreaElement>(null);
  const length = [...body.trim()].length;
  const errorGround = inBubble ? "w-fit rounded-lg bg-inset px-2.5 py-1" : "";
  const blocked = pending || length === 0 || length > maxCommentLength;

  async function submit() {
    setPending(true);
    setError(null);
    field.current?.focus(); // The button is disabled now and would lose it.
    try {
      await onSubmit(body);
      setBody("");
    } catch (err) {
      setError(errorMessage(err));
      if (err instanceof ApiError && err.status === 401) {
        void refresh(); // The session ended; a sign-in link replaces the form.
      }
    } finally {
      setPending(false);
    }
  }

  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        if (!blocked) {
          void submit();
        }
      }}
    >
      <label htmlFor={`${id}-body`} className="sr-only">
        {label}
      </label>
      <textarea
        ref={field}
        id={`${id}-body`}
        value={body}
        onChange={(e) => {
          setBody(e.target.value);
        }}
        placeholder={placeholder}
        rows={2}
        // Read-only, because a disabled field would lose keyboard focus.
        readOnly={pending}
        autoFocus={autoFocus}
        aria-describedby={length > counterFrom ? `${id}-length` : undefined}
        className={`${fieldClass} resize-y`}
      />
      {length > counterFrom ? (
        <p
          id={`${id}-length`}
          className={`mt-1.5 text-sm ${
            length > maxCommentLength ? `text-danger ${errorGround}` : "text-muted"
          }`}
        >
          {commentLengthLabel(length, maxCommentLength)}
        </p>
      ) : null}
      {error ? (
        <p role="alert" className={`${errorTextClass} ${errorGround} mt-2.5`}>
          {error}
        </p>
      ) : null}
      <div className="mt-3 flex flex-wrap justify-end gap-2">
        {onCancel ? (
          <button
            type="button"
            className={quietButtonClass}
            onClick={onCancel}
            disabled={pending}
          >
            {cancelEditLabel}
          </button>
        ) : null}
        <button type="submit" className={primaryButtonClass} disabled={blocked}>
          {pending ? pendingLabel : submitLabel}
        </button>
      </div>
    </form>
  );
}

function errorMessage(err: unknown): string {
  if (err instanceof ApiError && err.status === 404) {
    return commentGoneError;
  }
  const known = err instanceof ApiError && err.code !== null && err.status < 500;
  return known ? err.message : genericAuthError;
}

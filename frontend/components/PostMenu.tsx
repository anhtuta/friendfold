"use client";

import { useEffect, useId, useRef, useState } from "react";

import { deletePostLabel, editPostLabel, postOptionsLabel } from "@/lib/copy";

type PostMenuProps = {
  onEdit: () => void;
  onDelete: () => void;
};

const itemClass =
  "block w-full px-4 py-2 text-left text-sm hover:bg-background focus-visible:bg-background focus-visible:outline-none";

/** The author's actions on a post. Escape closes it and returns focus. */
export function PostMenu({ onEdit, onDelete }: PostMenuProps) {
  const id = useId();
  const [open, setOpen] = useState(false);
  const toggle = useRef<HTMLButtonElement>(null);
  const first = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (open) {
      first.current?.focus();
    }
  }, [open]);

  function close() {
    setOpen(false);
    toggle.current?.focus();
  }

  return (
    <div
      className="relative"
      onKeyDown={(e) => {
        if (e.key === "Escape" && open) {
          e.stopPropagation();
          close();
        }
      }}
    >
      <button
        ref={toggle}
        type="button"
        aria-label={postOptionsLabel}
        aria-expanded={open}
        aria-controls={`${id}-menu`}
        onClick={() => {
          setOpen((v) => !v);
        }}
        className="rounded-md px-2 py-1 text-subtle hover:bg-background hover:text-foreground focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
      >
        <svg aria-hidden="true" viewBox="0 0 20 20" className="h-5 w-5 fill-current">
          <path d="M4 10a1.5 1.5 0 1 1-3 0 1.5 1.5 0 0 1 3 0Zm7.5 0a1.5 1.5 0 1 1-3 0 1.5 1.5 0 0 1 3 0ZM19 10a1.5 1.5 0 1 1-3 0 1.5 1.5 0 0 1 3 0Z" />
        </svg>
      </button>
      {open ? (
        <div
          id={`${id}-menu`}
          className="absolute right-0 z-10 mt-1 w-36 overflow-hidden rounded-md border border-border bg-surface py-1 shadow-lg"
        >
          <button
            ref={first}
            type="button"
            className={`${itemClass} text-foreground`}
            onClick={() => {
              setOpen(false);
              onEdit();
            }}
          >
            {editPostLabel}
          </button>
          <button
            type="button"
            className={`${itemClass} text-danger`}
            onClick={() => {
              setOpen(false);
              onDelete();
            }}
          >
            {deletePostLabel}
          </button>
        </div>
      ) : null}
    </div>
  );
}

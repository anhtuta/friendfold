"use client";

import { useEffect, useId, useRef, useState } from "react";

import { deletePostLabel, editPostLabel, postOptionsLabel } from "@/lib/copy";
import {
  dangerOptionClass,
  iconButtonClass,
  optionClass,
  optionsPanelClass,
  smallIconButtonClass,
} from "@/lib/styles";

type PostMenuProps = {
  /** The button's name for screen readers. */
  label?: string;
  /** "sm" is for a comment. */
  size?: "sm" | "md";
  /** Leave out when the user may only delete. */
  onEdit?: () => void;
  onDelete: () => void;
};

/** Actions on a post or a comment. Escape closes it and returns focus. */
export function PostMenu({
  label = postOptionsLabel,
  size = "md",
  onEdit,
  onDelete,
}: PostMenuProps) {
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
      className="relative flex-none"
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
        aria-label={label}
        aria-expanded={open}
        aria-controls={`${id}-menu`}
        onClick={() => {
          setOpen((v) => !v);
        }}
        className={size === "sm" ? smallIconButtonClass : iconButtonClass}
      >
        <svg aria-hidden="true" viewBox="0 0 20 20" className="h-5 w-5 fill-current">
          <circle cx="3.5" cy="10" r="1.7" />
          <circle cx="10" cy="10" r="1.7" />
          <circle cx="16.5" cy="10" r="1.7" />
        </svg>
      </button>
      {open ? (
        <div
          id={`${id}-menu`}
          className={`${optionsPanelClass} absolute right-0 z-10 mt-1`}
        >
          {onEdit ? (
            <button
              ref={first}
              type="button"
              className={optionClass}
              onClick={() => {
                setOpen(false);
                onEdit();
              }}
            >
              {editPostLabel}
            </button>
          ) : null}
          <button
            ref={onEdit ? undefined : first}
            type="button"
            className={dangerOptionClass}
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

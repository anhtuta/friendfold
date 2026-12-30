"use client";

import { useEffect, useRef, useState, type FocusEvent, type KeyboardEvent } from "react";

/**
 * A button that opens a panel below it. The panel closes with Escape, with a
 * click elsewhere, or when Tab moves past it. Put `root` and the two handlers
 * on the element around both, and `toggle` on the button.
 */
export function useDropdown() {
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const toggle = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!open) {
      return;
    }
    function onPointerDown(e: PointerEvent) {
      if (e.target instanceof Node && !root.current?.contains(e.target)) {
        setOpen(false);
      }
    }
    document.addEventListener("pointerdown", onPointerDown);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
    };
  }, [open]);

  function closeAndRefocus() {
    setOpen(false);
    toggle.current?.focus();
  }

  function onKeyDown(e: KeyboardEvent) {
    if (e.key === "Escape" && open) {
      e.stopPropagation();
      closeAndRefocus();
    }
  }

  function onBlur(e: FocusEvent) {
    // Tab has moved past the panel. Safari has no relatedTarget for a click.
    if (e.relatedTarget && !e.currentTarget.contains(e.relatedTarget)) {
      setOpen(false);
    }
  }

  return { open, setOpen, root, toggle, closeAndRefocus, onKeyDown, onBlur };
}

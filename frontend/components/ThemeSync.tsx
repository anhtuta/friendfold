"use client";

import { useEffect } from "react";

import { showSavedTheme, themeStorageKey } from "@/lib/theme";

/** Follows a theme choice made in another tab. */
export function ThemeSync() {
  useEffect(() => {
    function onStorage(e: StorageEvent) {
      // The key is null when all storage was cleared.
      if (e.key === themeStorageKey || e.key === null) {
        showSavedTheme();
      }
    }
    function onPageShow(e: PageTransitionEvent) {
      // A page restored by Back got no events while it was away.
      if (e.persisted) {
        showSavedTheme();
      }
    }
    window.addEventListener("storage", onStorage);
    window.addEventListener("pageshow", onPageShow);
    return () => {
      window.removeEventListener("storage", onStorage);
      window.removeEventListener("pageshow", onPageShow);
    };
  }, []);

  return null;
}

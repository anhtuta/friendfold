export type ThemeChoice = "device" | "light" | "dark";

export const themeStorageKey = "friendfold-theme";

/**
 * Marks <html> with the saved choice before the page is drawn, so it never
 * shows the other theme first. It is the same text for every visitor (ADR 0015).
 */
export const themeScript = `try{var t=localStorage.getItem("${themeStorageKey}");if(t==="light"||t==="dark")document.documentElement.dataset.theme=t}catch(e){}`;

const listeners = new Set<() => void>();

/** What this page shows. "device" follows the device setting. */
export function currentThemeChoice(): ThemeChoice {
  const { theme } = document.documentElement.dataset;
  return theme === "light" || theme === "dark" ? theme : "device";
}

function show(value: string | null) {
  const { dataset } = document.documentElement;
  if (value === "light" || value === "dark") {
    dataset.theme = value;
  } else {
    delete dataset.theme;
  }
  for (const listener of listeners) {
    listener();
  }
}

/** Shows the choice at once and saves it on this device. */
export function chooseTheme(choice: ThemeChoice) {
  show(choice);
  try {
    if (choice === "device") {
      localStorage.removeItem(themeStorageKey);
    } else {
      localStorage.setItem(themeStorageKey, choice);
    }
  } catch {
    // Storage is blocked or full. The choice lasts until the page is reloaded.
  }
}

/** Shows what is saved now, for example after a change in another tab. */
export function showSavedTheme() {
  try {
    show(localStorage.getItem(themeStorageKey));
  } catch {
    // Storage is blocked, so there is nothing newer than what is shown.
  }
}

/** Calls the listener when the choice changes. Returns how to stop that. */
export function onThemeChange(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

"use client";

import { useId, useSyncExternalStore } from "react";

import {
  themeDarkLabel,
  themeDeviceHint,
  themeDeviceLabel,
  themeHeading,
  themeHint,
  themeLightLabel,
} from "@/lib/copy";
import { cardHeadingClass, formCardClass, radioClass, themeOptionClass } from "@/lib/styles";
import { chooseTheme, currentThemeChoice, onThemeChange, type ThemeChoice } from "@/lib/theme";

const options: { choice: ThemeChoice; label: string; hint?: string }[] = [
  { choice: "device", label: themeDeviceLabel, hint: themeDeviceHint },
  { choice: "light", label: themeLightLabel },
  { choice: "dark", label: themeDarkLabel },
];

/** The theme choice. It applies at once, so there is no Save button. */
export function ThemePicker() {
  const id = useId();
  // The server cannot know the choice.
  const current = useSyncExternalStore(onThemeChange, currentThemeChoice, () => "device");

  return (
    <fieldset aria-describedby={`${id}-hint`} className={`${formCardClass} min-w-0`}>
      <legend className="contents">
        <span className={`${cardHeadingClass} font-heading`}>{themeHeading}</span>
      </legend>
      <p id={`${id}-hint`} className="-mt-3.5 text-subtle">
        {themeHint}
      </p>
      <div className="grid grid-cols-[repeat(auto-fit,minmax(min(184px,100%),1fr))] gap-4">
        {options.map(({ choice, label, hint }) => (
          <label key={choice} className={themeOptionClass}>
            <Preview choice={choice} />
            <span className="flex items-start gap-2.5">
              <input
                type="radio"
                name={`${id}-theme`}
                value={choice}
                checked={current === choice}
                aria-labelledby={`${id}-${choice}-label`}
                aria-describedby={hint ? `${id}-${choice}` : undefined}
                onChange={() => {
                  chooseTheme(choice);
                }}
                className={radioClass}
              />
              <span id={`${id}-${choice}-label`} className="min-w-0 leading-6 font-semibold">
                {label}
              </span>
            </span>
            {hint ? (
              <span id={`${id}-${choice}`} className="-mt-3 pl-8 text-sm text-subtle">
                {hint}
              </span>
            ) : null}
          </label>
        ))}
      </div>
    </fieldset>
  );
}

/** A small drawing of Home. For the device setting, half in each theme. */
function Preview({ choice }: { choice: ThemeChoice }) {
  const half = choice === "device";
  return (
    <span className="flex aspect-8/5 w-full overflow-hidden rounded-[10px] ring-1 ring-border">
      {choice !== "dark" ? <Drawing theme="light" className={half ? "w-1/2 object-left" : "w-full"} /> : null}
      {choice !== "light" ? <Drawing theme="dark" className={half ? "w-1/2 object-right" : "w-full"} /> : null}
    </span>
  );
}

function Drawing({ theme, className }: { theme: "light" | "dark"; className: string }) {
  return (
    // A tiny SVG of our own; next/image has nothing to optimize.
    // eslint-disable-next-line @next/next/no-img-element
    <img src={`/theme-${theme}.svg`} alt="" className={`h-full object-cover ${className}`} />
  );
}

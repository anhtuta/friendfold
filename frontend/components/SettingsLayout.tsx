import Link from "next/link";
import type { ReactNode } from "react";

import {
  appearanceHeading,
  blocksHeading,
  changePasswordLink,
  settingsNavLabel,
  settingsProfileHeading,
} from "@/lib/copy";
import { pageHeadingClass, pageWidthClass, settingsLinkClass } from "@/lib/styles";

const pages = [
  { href: "/settings/profile", label: settingsProfileHeading },
  { href: "/settings/blocks", label: blocksHeading },
  { href: "/change-password", label: changePasswordLink },
  { href: "/settings/appearance", label: appearanceHeading },
] as const;

type SettingsLayoutProps = {
  /** The page being shown, which the menu marks. */
  current: (typeof pages)[number]["href"];
  heading: string;
  children: ReactNode;
};

/** A settings page, with the menu of all settings pages beside or above it. */
export function SettingsLayout({ current, heading, children }: SettingsLayoutProps) {
  return (
    <main
      className={`${pageWidthClass} grid items-start gap-x-12 gap-y-6 pt-12 pb-16 min-[940px]:grid-cols-[minmax(0,304fr)_minmax(0,720fr)]`}
    >
      <nav aria-label={settingsNavLabel} className="flex min-w-0 flex-col gap-1">
        {pages.map(({ href, label }) => (
          <Link
            key={href}
            href={href}
            aria-current={href === current ? "page" : undefined}
            className={settingsLinkClass(href === current)}
          >
            {label}
          </Link>
        ))}
      </nav>
      <div className="flex min-w-0 flex-col gap-6">
        <h1 className={`${pageHeadingClass} text-[44px] leading-[1.08]`}>{heading}</h1>
        {children}
      </div>
    </main>
  );
}

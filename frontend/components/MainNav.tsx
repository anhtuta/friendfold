"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";

import { friendsNavLabel, homeNavLabel, mainNavLabel, profileNavLabel } from "@/lib/copy";
import { currentNavLinkClass, navLinkClass } from "@/lib/styles";

type MainNavProps = {
  /** Null while the profile is loading or could not be loaded. */
  username: string | null;
};

/** Home, Friends and the user's own profile, with the current page marked. */
export function MainNav({ username }: MainNavProps) {
  const pathname = usePathname();
  const items: { href: string; label: string; icon: ReactNode }[] = [
    {
      href: "/",
      label: homeNavLabel,
      icon: <path d="M3 9.2 10 3l7 6.2V17h-4.8v-4.6H7.8V17H3Z" />,
    },
    {
      href: "/friends",
      label: friendsNavLabel,
      icon: (
        <>
          <circle cx="7.2" cy="6.8" r="2.9" />
          <path d="M1.8 16.6c0-3 2.4-4.9 5.4-4.9s5.4 1.9 5.4 4.9M13 4.2a2.7 2.7 0 0 1 0 5.2M15.2 12.2c1.8.6 3 2.2 3 4.4" />
        </>
      ),
    },
  ];
  if (username) {
    items.push({
      href: `/u/${username}`,
      label: profileNavLabel,
      icon: (
        <>
          <circle cx="10" cy="6.6" r="3.4" />
          <path d="M3.6 17c0-3.3 2.8-5.4 6.4-5.4s6.4 2.1 6.4 5.4" />
        </>
      ),
    });
  }

  return (
    // On small screens the navigation is a second row, under the logo.
    <nav
      aria-label={mainNavLabel}
      className="order-last flex w-full items-center gap-1 md:order-none md:mr-auto md:ml-[clamp(0px,calc(40vw-260px),216px)] md:w-auto"
    >
      {items.map(({ href, label, icon }) => {
        const current = pathname === href;
        return (
          <Link
            key={href}
            href={href}
            aria-current={current ? "page" : undefined}
            className={current ? currentNavLinkClass : navLinkClass}
          >
            <svg
              aria-hidden="true"
              viewBox="0 0 20 20"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.75"
              strokeLinecap="round"
              strokeLinejoin="round"
              className="h-5 w-5 flex-none max-[379px]:hidden"
            >
              {icon}
            </svg>
            {label}
          </Link>
        );
      })}
    </nav>
  );
}

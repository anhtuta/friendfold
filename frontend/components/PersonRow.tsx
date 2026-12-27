import Link from "next/link";
import type { ReactNode } from "react";

import { nameLinkClass } from "@/lib/styles";

import { Avatar } from "./Avatar";

type PersonRowProps = {
  person: { id: string; username: string; displayName: string; avatarUrl: string | null };
  /** "large" is for pages that are only a list of people. */
  size?: "regular" | "large";
  /** Buttons at the end of the row. They move below the name when space is short. */
  children?: ReactNode;
};

/** One person in a list, with a link to their profile. */
export function PersonRow({ person, size = "regular", children }: PersonRowProps) {
  const large = size === "large";
  return (
    <li className={`flex flex-wrap items-center gap-2 ${large ? "py-3.5" : "py-3"}`}>
      <div className={`flex min-w-0 grow basis-40 items-center ${large ? "gap-3.5" : "gap-3"}`}>
        <Avatar
          userId={person.id}
          displayName={person.displayName}
          src={person.avatarUrl}
          size={large ? "row" : "md"}
        />
        <Link
          href={`/u/${person.username}`}
          className={`${nameLinkClass} ${large ? "text-lg leading-[26px]" : "text-[17px] leading-6"}`}
        >
          {person.displayName}
        </Link>
      </div>
      {children ? (
        <div className="ml-auto flex flex-wrap items-center justify-end gap-2">{children}</div>
      ) : null}
    </li>
  );
}

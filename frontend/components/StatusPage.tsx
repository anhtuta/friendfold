import { pageWidthClass, statusTextClass } from "@/lib/styles";

import { StatusMessage } from "./StatusMessage";

type StatusPageProps = {
  /** "missing": what the visitor looked for is not here. "limited": they must wait. */
  kind: "missing" | "limited";
  heading: string;
  message: string;
};

const dolls = {
  missing: ["blue", "missing", "green", "violet"],
  limited: ["pink", "teal", "coral", "violet"],
} as const;

/** A whole page that only says why there is nothing to see. */
export function StatusPage({ kind, heading, message }: StatusPageProps) {
  return (
    <main className={`${pageWidthClass} flex shrink-0 grow flex-col justify-center pt-8 pb-16`}>
      <StatusMessage dolls={dolls[kind]} heading={heading}>
        <p className={statusTextClass}>{message}</p>
      </StatusMessage>
    </main>
  );
}

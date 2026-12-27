import type { ReactNode } from "react";

import type { Paper } from "@/lib/personPaper";

import { PaperDolls } from "./PaperDolls";

type StatusMessageProps = {
  dolls: readonly (Paper | "missing")[];
  heading: string;
  children: ReactNode;
};

/** An illustration, a heading and a short text, for when there is nothing else to show. */
export function StatusMessage({ dolls, heading, children }: StatusMessageProps) {
  return (
    <div className="flex flex-col items-center gap-5 text-center">
      <div className="w-110 max-w-full">
        <PaperDolls dolls={dolls} />
      </div>
      <h1 className="max-w-full text-[clamp(40px,13vw,52px)] leading-[1.08] font-extrabold tracking-[-0.02em] text-balance text-foreground">
        {heading}
      </h1>
      {children}
    </div>
  );
}

import type { ReactNode } from "react";

import { tagline } from "@/lib/copy";
import { accentGroundClass, pageWidthClass } from "@/lib/styles";

import { PaperDolls } from "./PaperDolls";

type AccountLayoutProps = {
  heading: string;
  children?: ReactNode;
};

/** Pages about getting into an account: the form, and an illustration beside or below it. */
export function AccountLayout({ heading, children }: AccountLayoutProps) {
  return (
    <main
      className={`${pageWidthClass} flex shrink-0 grow flex-wrap items-stretch gap-x-18 gap-y-8 pt-8 pb-16`}
    >
      <div className="flex min-w-0 flex-[1_1_400px] flex-col justify-center gap-7 py-6">
        <h1 className="text-[44px] leading-[1.08] font-extrabold tracking-[-0.02em] text-balance text-foreground">
          {heading}
        </h1>
        {children}
      </div>
      <div
        className={`${accentGroundClass} flex min-h-140 min-w-0 flex-[1_1_440px] flex-col justify-between gap-10 overflow-hidden rounded-[32px] px-10 pt-10`}
      >
        <p className="font-heading text-[clamp(44px,15.4vw,60px)] leading-[0.98] font-extrabold tracking-[-0.035em] text-balance">
          {tagline}
        </p>
        <div className="-mx-10">
          <PaperDolls dolls={["blue", "coral", "green", "violet"]} />
        </div>
      </div>
    </main>
  );
}

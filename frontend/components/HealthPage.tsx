import Link from "next/link";

import {
  healthHeading,
  healthOk,
  healthUnavailable,
  healthUnreachable,
  homeNavLabel,
} from "@/lib/copy";
import type { ReadyStatus } from "@/lib/readyStatus";
import { pageWidthClass, secondaryButtonClass } from "@/lib/styles";

import { StatusMessage } from "./StatusMessage";

const statusLabel: Record<ReadyStatus["kind"], string> = {
  ok: healthOk,
  unavailable: healthUnavailable,
  unreachable: healthUnreachable,
};

export function HealthPage({ status }: { status: ReadyStatus }) {
  const ok = status.kind === "ok";
  return (
    <main className={`${pageWidthClass} flex shrink-0 grow flex-col justify-center pt-8 pb-16`}>
      <StatusMessage
        dolls={
          ok
            ? ["green", "green", "green", "green"]
            : ["blue", "missing", "missing", "violet"]
        }
        heading={healthHeading}
      >
        <p
          role="status"
          className={`font-heading text-[28px] leading-9 font-extrabold ${ok ? "text-success" : "text-danger"}`}
        >
          {statusLabel[status.kind]}
        </p>
        <Link href="/" className={secondaryButtonClass}>
          {homeNavLabel}
        </Link>
      </StatusMessage>
    </main>
  );
}

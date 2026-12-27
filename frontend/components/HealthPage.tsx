import Link from "next/link";

import {
  healthHeading,
  healthOk,
  healthUnavailable,
  healthUnreachable,
  homeNavLabel,
} from "@/lib/copy";
import type { ReadyStatus } from "@/lib/readyStatus";
import { linkClass } from "@/lib/styles";

const statusLabel: Record<ReadyStatus["kind"], string> = {
  ok: healthOk,
  unavailable: healthUnavailable,
  unreachable: healthUnreachable,
};

export function HealthPage({ status }: { status: ReadyStatus }) {
  return (
    <main className="mx-auto flex w-full max-w-xl flex-1 flex-col justify-center gap-4 px-6 py-16">
      <h1 className="text-4xl font-semibold tracking-tight text-foreground">
        {healthHeading}
      </h1>
      <p role="status" className="text-lg text-muted">
        {statusLabel[status.kind]}
      </p>
      <p>
        <Link href="/" className={`${linkClass} text-sm`}>
          {homeNavLabel}
        </Link>
      </p>
    </main>
  );
}

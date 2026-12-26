import type { Paper } from "@/lib/personPaper";

type PaperDollsProps = {
  /** From left to right. "missing" is a dashed outline, where someone should be. */
  dolls: readonly (Paper | "missing")[];
};

// The left half of each doll. The right half is its mirror image, in the dark tone.
const skirt =
  "M50 15 A20 20 0 0 0 50 55 Z M50 60 L39 61 L0 88 L0 108 L35 95 L18 156 L33 156 L33 200 L47 200 L47 156 L50 156 Z";
const trousers =
  "M50 15 A20 20 0 0 0 50 55 Z M50 60 L37 61 L0 88 L0 108 L31 92 L29 134 L26 200 L45 200 L49 146 L50 146 Z";

const skirtOutline =
  "M39 61 L6 85 M35 95 L18 156 H33 V199 H47 V156 H53 V199 H67 V156 H82 L65 95 M61 61 L94 85 M39 61 H61";
const trousersOutline =
  "M37 61 L6 85 M31 94 L29 134 L26 199 H45 L50 146 L55 199 H74 L71 134 L69 94 M63 61 L94 85 M37 61 H63";

/** A chain of paper dolls holding hands. Decoration, so screen readers skip it. */
export function PaperDolls({ dolls }: PaperDollsProps) {
  return (
    <svg
      aria-hidden="true"
      viewBox={`0 10 ${dolls.length * 100} 190`}
      preserveAspectRatio="xMidYMax meet"
      className="block w-full"
    >
      {dolls.map((doll, i) => {
        const wearsSkirt = i % 2 === 0;
        const at = `translate(${i * 100} 0)`;
        if (doll === "missing") {
          return (
            <g
              key={i}
              transform={at}
              className="fill-none stroke-subtle"
              strokeWidth="3"
              strokeDasharray="7 6"
            >
              <circle cx="50" cy="35" r="20" />
              <path d={wearsSkirt ? skirtOutline : trousersOutline} />
            </g>
          );
        }
        const half = wearsSkirt ? skirt : trousers;
        return (
          <g key={i} transform={at} data-paper={doll}>
            <path d={half} fill="var(--paper-light)" />
            <path d={half} fill="var(--paper-dark)" transform="translate(100 0) scale(-1 1)" />
          </g>
        );
      })}
    </svg>
  );
}

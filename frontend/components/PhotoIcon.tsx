/** Beside the name of a button that chooses photos. */
export function PhotoIcon() {
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 20 20"
      className="h-5 w-5 flex-none fill-none stroke-current stroke-[1.75]"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <rect x="2.5" y="3.5" width="15" height="13" rx="2.5" />
      <circle cx="7" cy="8" r="1.4" />
      <path d="m3 14.5 4.4-3.6 3 2.4 3-3 4 3.7" />
    </svg>
  );
}

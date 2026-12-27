type ErrorLineProps = {
  message: string;
};

/** Says that part of a page could not be loaded. A retry button goes beside it. */
export function ErrorLine({ message }: ErrorLineProps) {
  return (
    <p role="alert" className="flex items-start gap-2.5 font-semibold text-danger">
      <svg
        aria-hidden="true"
        viewBox="0 0 20 20"
        className="mt-px h-5.5 w-5.5 flex-none fill-none stroke-current stroke-[1.75]"
        strokeLinecap="round"
        strokeLinejoin="round"
      >
        <circle cx="10" cy="10" r="7.5" />
        <path d="M10 6v4.6M10 13.7v.1" />
      </svg>
      <span className="min-w-0">{message}</span>
    </p>
  );
}

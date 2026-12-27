import type { ReactNode } from "react";

type NoteProps = {
  kind: "error" | "success";
  children: ReactNode;
  className?: string;
};

/** A framed message about a form or a page. Screen readers announce it. */
export function Note({ kind, children, className = "" }: NoteProps) {
  const error = kind === "error";
  return (
    <div
      role={error ? "alert" : "status"}
      className={`flex items-start gap-2.5 rounded-[14px] border-2 bg-inset px-3.5 py-2.5 text-[15px] leading-[22px] font-semibold ${
        error ? "border-danger text-danger" : "border-success text-success"
      } ${className}`}
    >
      <svg
        aria-hidden="true"
        viewBox="0 0 20 20"
        className="h-[22px] w-[22px] flex-none fill-none stroke-current stroke-[1.75]"
        strokeLinecap="round"
        strokeLinejoin="round"
      >
        <circle cx="10" cy="10" r="7.5" />
        <path d={error ? "M10 6v4.6M10 13.7v.1" : "m6.8 10.2 2.3 2.3 4.2-4.6"} />
      </svg>
      <span className="min-w-0">{children}</span>
    </div>
  );
}

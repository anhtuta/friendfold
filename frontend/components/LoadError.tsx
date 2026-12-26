import { statusTextClass, submitButtonClass } from "@/lib/styles";

import { RetryButton } from "./RetryButton";
import { StatusMessage } from "./StatusMessage";

type LoadErrorProps = {
  /** With a heading, the error stands in for the whole page. */
  heading?: string;
  message: string;
};

/** Says what failed to load and lets the user try again without leaving the page. */
export function LoadError({ heading, message }: LoadErrorProps) {
  if (heading) {
    return (
      <div role="alert">
        <StatusMessage dolls={["blue", "missing", "missing", "violet"]} heading={heading}>
          <p className={statusTextClass}>{message}</p>
          <RetryButton className={submitButtonClass} />
        </StatusMessage>
      </div>
    );
  }
  return (
    <div role="alert" className="flex flex-col items-start gap-4">
      <p className="text-muted">{message}</p>
      <RetryButton className={submitButtonClass} />
    </div>
  );
}

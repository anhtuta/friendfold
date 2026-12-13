import { RetryButton } from "./RetryButton";

type LoadErrorProps = {
  heading?: string;
  message: string;
};

/** Says what failed to load and lets the user try again without leaving the page. */
export function LoadError({ heading, message }: LoadErrorProps) {
  return (
    <div role="alert" className="flex flex-col items-start gap-4">
      {heading ? (
        <h1 className="text-2xl font-semibold text-foreground">{heading}</h1>
      ) : null}
      <p className="text-muted">{message}</p>
      <RetryButton className="rounded-md bg-accent px-4 py-2 font-medium text-on-accent hover:opacity-90 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:opacity-60" />
    </div>
  );
}

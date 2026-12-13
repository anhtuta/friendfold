import type { PostPrivacy } from "@/lib/api/client";
import { postPrivacyLabels, privacySelectLabel } from "@/lib/copy";

type PrivacySelectProps = {
  id: string;
  value: PostPrivacy;
  onChange: (value: PostPrivacy) => void;
  disabled?: boolean;
};

const order: PostPrivacy[] = ["public", "friends", "onlyMe"];

function isPrivacy(value: string): value is PostPrivacy {
  return (order as string[]).includes(value);
}

export function PrivacySelect({ id, value, onChange, disabled }: PrivacySelectProps) {
  return (
    <div className="flex items-center gap-2">
      <label htmlFor={id} className="text-sm text-muted">
        {privacySelectLabel}
      </label>
      <select
        id={id}
        value={value}
        disabled={disabled}
        onChange={(e) => {
          if (isPrivacy(e.target.value)) {
            onChange(e.target.value);
          }
        }}
        className="rounded-md border border-border bg-surface px-2 py-1.5 text-sm text-foreground focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:opacity-60"
      >
        {order.map((p) => (
          <option key={p} value={p}>
            {postPrivacyLabels[p]}
          </option>
        ))}
      </select>
    </div>
  );
}

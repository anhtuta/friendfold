"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

import {
  acceptFriendRequest,
  blockUser,
  cancelFriendRequest,
  declineFriendRequest,
  fetchRelationship,
  sendFriendRequest,
  unfriendUser,
  type Relationship,
} from "@/lib/api/client";
import {
  acceptFriendLabel,
  addFriendLabel,
  blockConfirm,
  blockKeepLabel,
  blockLabel,
  cancelRequestLabel,
  declineFriendLabel,
  friendSignInPrompt,
  friendsStatusLabel,
  genericAuthError,
  requestedLabel,
  signInLabel,
  unfriendConfirm,
  unfriendKeepLabel,
  unfriendLabel,
} from "@/lib/copy";

import { useAuth } from "./AuthProvider";

const primaryClass =
  "rounded-md bg-accent px-4 py-2 text-sm font-medium text-on-accent hover:opacity-90 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:opacity-60";

const secondaryClass =
  "rounded-md border border-border bg-surface px-4 py-2 text-sm font-medium text-foreground hover:bg-background focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:opacity-60";

const dangerClass =
  "rounded-md border border-danger px-4 py-2 text-sm font-medium text-danger hover:bg-surface focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-danger disabled:opacity-60";

type FriendButtonProps = {
  username: string;
  userId: string;
};

export function FriendButton({ username, userId }: FriendButtonProps) {
  const router = useRouter();
  const { user, ready } = useAuth();
  const [rel, setRel] = useState<Relationship | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(false);
  const [confirmUnfriend, setConfirmUnfriend] = useState(false);
  const [confirmBlock, setConfirmBlock] = useState(false);

  const load = useCallback(async () => {
    const next = await fetchRelationship(username);
    setRel(next);
    setConfirmUnfriend(false);
    setConfirmBlock(false);
  }, [username]);

  useEffect(() => {
    if (!ready || !user) {
      return;
    }
    let cancelled = false;
    (async () => {
      try {
        const next = await fetchRelationship(username);
        if (!cancelled) {
          setRel(next);
        }
      } catch {
        if (!cancelled) {
          setError(genericAuthError);
        }
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [ready, user, username]);

  async function run(action: () => Promise<unknown>) {
    setError(null);
    setPending(true);
    try {
      await action();
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : genericAuthError);
    } finally {
      setPending(false);
    }
  }

  if (!ready) {
    return null;
  }

  if (!user) {
    return (
      <p className="mt-4 text-sm text-muted">
        {friendSignInPrompt}{" "}
        <Link
          href="/login"
          className="text-accent underline underline-offset-2 hover:text-foreground focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
        >
          {signInLabel}
        </Link>
      </p>
    );
  }

  if (rel === null || rel.status === "self") {
    return error ? (
      <p role="alert" className="mt-4 text-sm text-danger">
        {error}
      </p>
    ) : null;
  }

  return (
    <div className="mt-4 flex flex-wrap items-center gap-2">
      {error ? (
        <p role="alert" className="w-full text-sm text-danger">
          {error}
        </p>
      ) : null}
      {rel.status === "none" ? (
        <button
          type="button"
          className={primaryClass}
          disabled={pending}
          onClick={() => {
            void run(() => sendFriendRequest(username));
          }}
        >
          {addFriendLabel}
        </button>
      ) : null}
      {rel.status === "outgoing" ? (
        <button
          type="button"
          className={secondaryClass}
          disabled={pending || rel.requestId === null}
          aria-label={cancelRequestLabel}
          onClick={() => {
            const requestId = rel.requestId;
            if (requestId === null) {
              return;
            }
            void run(() => cancelFriendRequest(requestId));
          }}
        >
          {requestedLabel}
        </button>
      ) : null}
      {rel.status === "incoming" ? (
        <>
          <button
            type="button"
            className={primaryClass}
            disabled={pending || rel.requestId === null}
            onClick={() => {
              const requestId = rel.requestId;
              if (requestId === null) {
                return;
              }
              void run(() => acceptFriendRequest(requestId));
            }}
          >
            {acceptFriendLabel}
          </button>
          <button
            type="button"
            className={dangerClass}
            disabled={pending || rel.requestId === null}
            onClick={() => {
              const requestId = rel.requestId;
              if (requestId === null) {
                return;
              }
              void run(() => declineFriendRequest(requestId));
            }}
          >
            {declineFriendLabel}
          </button>
        </>
      ) : null}
      {rel.status === "friends" && !confirmUnfriend ? (
        <button
          type="button"
          className={secondaryClass}
          disabled={pending}
          onClick={() => {
            setConfirmUnfriend(true);
          }}
        >
          {friendsStatusLabel}
        </button>
      ) : null}
      {rel.status === "friends" && confirmUnfriend ? (
        <>
          <p className="w-full text-sm text-muted">{unfriendConfirm}</p>
          <button
            type="button"
            className={dangerClass}
            disabled={pending}
            onClick={() => {
              void run(() => unfriendUser(userId));
            }}
          >
            {unfriendLabel}
          </button>
          <button
            type="button"
            className={secondaryClass}
            disabled={pending}
            onClick={() => {
              setConfirmUnfriend(false);
            }}
          >
            {unfriendKeepLabel}
          </button>
        </>
      ) : null}
      {!confirmUnfriend && !confirmBlock ? (
        <button
          type="button"
          className={dangerClass}
          disabled={pending}
          onClick={() => {
            setConfirmBlock(true);
          }}
        >
          {blockLabel}
        </button>
      ) : null}
      {confirmBlock ? (
        <>
          <p className="w-full text-sm text-muted">{blockConfirm}</p>
          <button
            type="button"
            className={dangerClass}
            disabled={pending}
            onClick={() => {
              void run(async () => {
                await blockUser(username);
                router.refresh();
              });
            }}
          >
            {blockLabel}
          </button>
          <button
            type="button"
            className={secondaryClass}
            disabled={pending}
            onClick={() => {
              setConfirmBlock(false);
            }}
          >
            {blockKeepLabel}
          </button>
        </>
      ) : null}
    </div>
  );
}

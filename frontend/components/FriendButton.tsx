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
import {
  dangerButtonClass,
  dangerConfirmButtonClass,
  linkClass,
  primaryButtonClass,
  secondaryButtonClass,
} from "@/lib/styles";

import { useAuth } from "./AuthProvider";
import { Note } from "./Note";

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
        <Link href="/login" className={linkClass}>
          {signInLabel}
        </Link>
      </p>
    );
  }

  if (rel === null || rel.status === "self") {
    return error ? (
      <Note kind="error" className="mt-4">{error}</Note>
    ) : null;
  }

  return (
    <div className="mt-4 flex flex-wrap items-center gap-2">
      {error ? (
        <Note kind="error" className="w-full">{error}</Note>
      ) : null}
      {rel.status === "none" ? (
        <button
          type="button"
          className={primaryButtonClass}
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
          className={secondaryButtonClass}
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
            className={primaryButtonClass}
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
            className={dangerButtonClass}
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
          className={secondaryButtonClass}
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
            className={dangerConfirmButtonClass}
            disabled={pending}
            onClick={() => {
              void run(() => unfriendUser(userId));
            }}
          >
            {unfriendLabel}
          </button>
          <button
            type="button"
            className={secondaryButtonClass}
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
          className={dangerButtonClass}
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
            className={dangerConfirmButtonClass}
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
            className={secondaryButtonClass}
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

"use client";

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
  friendsStatusLabel,
  genericAuthError,
  requestedLabel,
  unfriendConfirm,
  unfriendKeepLabel,
  unfriendLabel,
} from "@/lib/copy";
import {
  dangerButtonClass,
  dangerConfirmButtonClass,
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

  // Signed out, ProfileFriends asks to sign in.
  if (!ready || !user) {
    return null;
  }

  if (rel === null || rel.status === "self") {
    return error ? (
      <Note kind="error">{error}</Note>
    ) : null;
  }

  return (
    <div className="flex max-w-md flex-wrap items-center gap-2">
      {error ? (
        <Note kind="error" className="w-full">{error}</Note>
      ) : null}
      {rel.status === "none" && !confirmBlock ? (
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
      {rel.status === "outgoing" && !confirmBlock ? (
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
      {rel.status === "incoming" && !confirmBlock ? (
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
      {rel.status === "friends" && !confirmUnfriend && !confirmBlock ? (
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
          <p className="w-full">{unfriendConfirm}</p>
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
          <p className="w-full">{blockConfirm}</p>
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

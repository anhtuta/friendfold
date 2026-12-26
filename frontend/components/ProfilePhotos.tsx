"use client";

import { useState } from "react";

import {
  deleteProfileImage,
  uploadProfileImage,
  type MeProfile,
} from "@/lib/api/client";
import { clientImageHint } from "@/lib/clientImageHint";
import {
  avatarLabel,
  chooseAvatarLabel,
  chooseCoverLabel,
  coverLabel,
  genericAuthError,
  photoTypeHint,
  removeAvatarLabel,
  removeCoverLabel,
} from "@/lib/copy";
import { linkClass } from "@/lib/styles";

import { Avatar } from "./Avatar";
import { CoverPhoto } from "./CoverPhoto";
import { Note } from "./Note";

// The input inside is the real control, so its focus shows on the label.
const fileLinkClass = `${linkClass} cursor-pointer rounded-sm text-sm has-focus-visible:outline-3 has-focus-visible:outline-offset-3 has-focus-visible:outline-focus`;

type ProfilePhotosProps = {
  profile: MeProfile;
  refresh: () => Promise<void>;
};

export function ProfilePhotos({ profile, refresh }: ProfilePhotosProps) {
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState<"avatar" | "cover" | "none">("none");

  async function onFile(kind: "avatar" | "cover", file: File | undefined) {
    if (!file) {
      return;
    }
    const hint = clientImageHint(file, kind);
    if (hint) {
      setError(hint);
      return;
    }
    setError(null);
    setPending(kind);
    try {
      await uploadProfileImage(kind, file);
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : genericAuthError);
    } finally {
      setPending("none");
    }
  }

  async function onRemove(kind: "avatar" | "cover") {
    setError(null);
    setPending(kind);
    try {
      await deleteProfileImage(kind);
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : genericAuthError);
    } finally {
      setPending("none");
    }
  }

  return (
    <section className="flex flex-col gap-4">
      {error ? (
        <Note kind="error">{error}</Note>
      ) : null}
      <div>
        <p className="text-sm text-muted">{avatarLabel}</p>
        <div className="mt-2 flex items-center gap-4">
          <Avatar userId={profile.id} displayName={profile.displayName} src={profile.avatarUrl} size="lg" />
          <label className={fileLinkClass}>
            {chooseAvatarLabel}
            <input
              className="sr-only"
              type="file"
              name="avatar"
              accept="image/jpeg,image/png,image/webp"
              disabled={pending !== "none"}
              onChange={(e) => {
                void onFile("avatar", e.target.files?.[0]);
                e.target.value = "";
              }}
            />
          </label>
          {profile.avatarUrl ? (
            <button
              type="button"
              disabled={pending !== "none"}
              onClick={() => {
                void onRemove("avatar");
              }}
              className={`${linkClass} text-sm`}
            >
              {removeAvatarLabel}
            </button>
          ) : null}
        </div>
      </div>
      <div>
        <p className="text-sm text-muted">{coverLabel}</p>
        <div className="mt-2 overflow-hidden rounded-[14px]">
          <CoverPhoto userId={profile.id} displayName={profile.displayName} src={profile.coverUrl} />
        </div>
        <div className="mt-2 flex gap-4">
          <label className={fileLinkClass}>
            {chooseCoverLabel}
            <input
              className="sr-only"
              type="file"
              name="cover"
              accept="image/jpeg,image/png,image/webp"
              disabled={pending !== "none"}
              onChange={(e) => {
                void onFile("cover", e.target.files?.[0]);
                e.target.value = "";
              }}
            />
          </label>
          {profile.coverUrl ? (
            <button
              type="button"
              disabled={pending !== "none"}
              onClick={() => {
                void onRemove("cover");
              }}
              className={`${linkClass} text-sm`}
            >
              {removeCoverLabel}
            </button>
          ) : null}
        </div>
      </div>
      <p className="text-sm text-subtle">{photoTypeHint}</p>
    </section>
  );
}

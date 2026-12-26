"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

import { patchMyProfile, type MeProfile } from "@/lib/api/client";
import {
  bioLabel,
  displayNameLabel,
  genericAuthError,
  profileLoadFailed,
  settingsProfileHeading,
  settingsProfileSaved,
  settingsProfileSubmit,
  usernameCooldownMessage,
  usernameHint,
  usernameLabel,
} from "@/lib/copy";
import {
  columnWidthClass,
  fieldClass,
  formCardClass,
  labelClass,
  lockedFieldClass,
  submitButtonClass,
} from "@/lib/styles";
import { usernameCooldownEndsAt } from "@/lib/usernameCooldown";

import { AuthPending } from "./AuthPending";
import { useAuth } from "./AuthProvider";
import { LoadError } from "./LoadError";
import { Note } from "./Note";
import { ProfilePhotos } from "./ProfilePhotos";
import { SettingsLayout } from "./SettingsLayout";

export function SettingsProfileForm() {
  const router = useRouter();
  const { user, profile, ready, profileFailed, refresh } = useAuth();

  useEffect(() => {
    if (ready && !user) {
      router.replace("/login");
    }
  }, [ready, user, router]);

  if (user && !profile && profileFailed) {
    return (
      <SettingsLayout current="/settings/profile" heading={settingsProfileHeading}>
        <div className={formCardClass}>
          <LoadError message={profileLoadFailed} />
        </div>
      </SettingsLayout>
    );
  }

  if (!ready || !user || !profile) {
    return (
      <main className={`${columnWidthClass} flex grow flex-col justify-center py-16`}>
        <AuthPending />
      </main>
    );
  }

  return (
    <SettingsProfileFields profile={profile} refresh={refresh} />
  );
}

function SettingsProfileFields({
  profile,
  refresh,
}: {
  profile: MeProfile;
  refresh: () => Promise<void>;
}) {
  const [displayName, setDisplayName] = useState(profile.displayName);
  const [bio, setBio] = useState(profile.bio);
  const [username, setUsername] = useState(profile.username ?? "");
  const [error, setError] = useState<string | null>(null);
  const [saved, setSaved] = useState(false);
  const [pending, setPending] = useState(false);

  const cooldownEnds = usernameCooldownEndsAt(profile.usernameChangedAt);
  const usernameLocked = cooldownEnds !== null;

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError(null);
    setSaved(false);
    setPending(true);
    try {
      const body: {
        displayName: string;
        bio: string;
        username?: string;
      } = { displayName, bio };
      if (!usernameLocked) {
        body.username = username;
      }
      await patchMyProfile(body);
      await refresh();
      setSaved(true);
    } catch (err) {
      setError(err instanceof Error ? err.message : genericAuthError);
    } finally {
      setPending(false);
    }
  }

  return (
    <SettingsLayout current="/settings/profile" heading={settingsProfileHeading}>
      <ProfilePhotos profile={profile} refresh={refresh} />
      <form onSubmit={onSubmit} className={formCardClass} noValidate>
        {error ? (
          <Note kind="error">{error}</Note>
        ) : null}
        {saved ? (
          <Note kind="success">{settingsProfileSaved}</Note>
        ) : null}
        <label className={labelClass}>
          {displayNameLabel}
          <input
            className={`${fieldClass} mt-2`}
            name="displayName"
            autoComplete="name"
            required
            maxLength={80}
            value={displayName}
            onChange={(e) => setDisplayName(e.target.value)}
          />
        </label>
        <label className={labelClass}>
          {bioLabel}
          <textarea
            className={`${fieldClass} mt-2`}
            name="bio"
            maxLength={160}
            rows={3}
            value={bio}
            onChange={(e) => setBio(e.target.value)}
          />
        </label>
        <label className={labelClass}>
          {usernameLabel}
          <input
            className={`${usernameLocked ? lockedFieldClass : fieldClass} mt-2`}
            name="username"
            autoComplete="username"
            required
            minLength={3}
            maxLength={20}
            pattern="[A-Za-z0-9_]+"
            value={username}
            readOnly={usernameLocked}
            onChange={(e) => setUsername(e.target.value)}
          />
        </label>
        <p className="-mt-3 text-sm text-subtle">
          {usernameLocked ? usernameCooldownMessage : usernameHint}
        </p>
        <button
          type="submit"
          disabled={pending}
          className={`${submitButtonClass} self-start`}
        >
          {settingsProfileSubmit}
        </button>
      </form>
    </SettingsLayout>
  );
}

"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

import { patchMyProfile, type MeProfile } from "@/lib/api/client";
import {
  bioLabel,
  blocksSettingsLink,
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
  fieldClass,
  labelClass,
  linkClass,
  lockedFieldClass,
  submitButtonClass,
} from "@/lib/styles";
import { usernameCooldownEndsAt } from "@/lib/usernameCooldown";

import { AuthPending } from "./AuthPending";
import { useAuth } from "./AuthProvider";
import { LoadError } from "./LoadError";
import { Note } from "./Note";
import { ProfilePhotos } from "./ProfilePhotos";

export function SettingsProfileForm() {
  const router = useRouter();
  const { user, profile, ready, profileFailed, refresh } = useAuth();

  useEffect(() => {
    if (ready && !user) {
      router.replace("/login");
    }
  }, [ready, user, router]);

  if (!ready || !user || !profile) {
    return (
      <main className="mx-auto flex min-h-[calc(100vh-4rem)] max-w-xl flex-col justify-center gap-4 px-6 py-16">
        {user && profileFailed ? (
          <LoadError message={profileLoadFailed} />
        ) : (
          <AuthPending />
        )}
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
    <main className="mx-auto flex min-h-[calc(100vh-4rem)] max-w-xl flex-col justify-center gap-6 px-6 py-16">
      <h1 className="text-3xl font-semibold tracking-tight text-foreground">
        {settingsProfileHeading}
      </h1>
      <p>
        <Link href="/settings/blocks" className={`${linkClass} text-sm`}>
          {blocksSettingsLink}
        </Link>
      </p>
      <form onSubmit={onSubmit} className="flex flex-col gap-4" noValidate>
        {error ? (
          <Note kind="error">{error}</Note>
        ) : null}
        {saved ? (
          <Note kind="success">{settingsProfileSaved}</Note>
        ) : null}
        <ProfilePhotos profile={profile} refresh={refresh} />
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
        <p className="text-sm text-subtle">
          {usernameLocked ? usernameCooldownMessage : usernameHint}
        </p>
        <button
          type="submit"
          disabled={pending}
          className={`${submitButtonClass} mt-1`}
        >
          {settingsProfileSubmit}
        </button>
      </form>
    </main>
  );
}

import type { PublicProfile } from "@/lib/api/client";
import {
  profileHandlePrefix,
  profileNotFoundBody,
  profileNotFoundHeading,
} from "@/lib/copy";
import { columnWidthClass } from "@/lib/styles";

import { Avatar } from "./Avatar";
import { CoverPhoto } from "./CoverPhoto";
import { FriendButton } from "./FriendButton";
import { ProfileFriends } from "./ProfileFriends";
import { ProfilePosts } from "./ProfilePosts";

type ProfilePageProps = {
  profile: PublicProfile | null;
};

export function ProfilePage({ profile }: ProfilePageProps) {
  if (profile === null) {
    return (
      <main className={`${columnWidthClass} py-16`}>
        <h1 className="text-2xl font-semibold text-foreground">
          {profileNotFoundHeading}
        </h1>
        <p className="mt-2 text-muted">{profileNotFoundBody}</p>
      </main>
    );
  }

  return (
    <main className="w-full">
      <CoverPhoto userId={profile.id} displayName={profile.displayName} src={profile.coverUrl} />
      <div className={`relative ${columnWidthClass} pb-16`}>
        <div className="-mt-18">
          <Avatar userId={profile.id} displayName={profile.displayName} src={profile.avatarUrl} size="xl" />
        </div>
        <h1 className="mt-4 text-2xl font-semibold text-foreground">
          {profile.displayName}
        </h1>
        <p className="text-sm text-subtle">
          {profileHandlePrefix}
          {profile.username}
        </p>
        {profile.bio !== "" ? (
          <p className="mt-4 text-muted">{profile.bio}</p>
        ) : null}
        <FriendButton username={profile.username} userId={profile.id} />
        <ProfileFriends username={profile.username} />
        <ProfilePosts username={profile.username} />
      </div>
    </main>
  );
}

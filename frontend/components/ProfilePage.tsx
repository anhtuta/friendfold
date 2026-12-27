import type { PublicProfile } from "@/lib/api/client";
import {
  profileHandlePrefix,
  profileNotFoundBody,
  profileNotFoundHeading,
} from "@/lib/copy";
import { pageHeadingClass, pageWidthClass, sideLeftClass } from "@/lib/styles";

import { Avatar } from "./Avatar";
import { CoverPhoto } from "./CoverPhoto";
import { FriendButton } from "./FriendButton";
import { ProfileFriends } from "./ProfileFriends";
import { ProfilePosts } from "./ProfilePosts";
import { StatusPage } from "./StatusPage";

type ProfilePageProps = {
  profile: PublicProfile | null;
};

export function ProfilePage({ profile }: ProfilePageProps) {
  if (profile === null) {
    return (
      <StatusPage
        kind="missing"
        heading={profileNotFoundHeading}
        message={profileNotFoundBody}
      />
    );
  }

  return (
    <main className={`${pageWidthClass} pt-8 pb-16`}>
      <CoverPhoto
        userId={profile.id}
        displayName={profile.displayName}
        src={profile.coverUrl}
        className="h-60 rounded-[28px]"
      />
      <div className="flex flex-wrap items-end gap-x-6 gap-y-4 px-6">
        <div className="relative -mt-18">
          <Avatar userId={profile.id} displayName={profile.displayName} src={profile.avatarUrl} size="xl" />
        </div>
        <div className="min-w-0 grow basis-65 pt-4">
          <h1 className={`${pageHeadingClass} text-5xl leading-[1.08]`}>{profile.displayName}</h1>
          <p className="mt-1 text-[17px] leading-6 wrap-anywhere text-subtle">
            {profileHandlePrefix}
            {profile.username}
          </p>
        </div>
        <FriendButton username={profile.username} userId={profile.id} />
      </div>
      {profile.bio !== "" ? (
        <p className="mx-6 mt-5 max-w-160 text-[19px] leading-[30px] wrap-anywhere">{profile.bio}</p>
      ) : null}
      <div className={`${sideLeftClass} mt-8`}>
        <div className="min-w-0">
          <ProfileFriends username={profile.username} />
        </div>
        <ProfilePosts username={profile.username} />
      </div>
    </main>
  );
}

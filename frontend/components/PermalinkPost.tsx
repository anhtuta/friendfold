"use client";

import { useRouter } from "next/navigation";

import type { Post } from "@/lib/api/client";

import { PostItem } from "./PostItem";

/** The post on its own page. Deleting it goes back to the author's profile. */
export function PermalinkPost({ post }: { post: Post }) {
  const router = useRouter();
  return (
    <PostItem
      post={post}
      onDeleted={(deleted) => {
        router.replace(`/u/${deleted.author.username}`);
      }}
    />
  );
}

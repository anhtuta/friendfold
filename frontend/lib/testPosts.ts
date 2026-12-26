import type { Post, PostPhoto } from "@/lib/api/client";

/** Builds a post for tests. IDs and names are obviously fake. */
export function makePost(overrides: Partial<Post> = {}): Post {
  return {
    id: "193848201234567893",
    author: {
      id: "193848201234567890",
      username: "minh",
      displayName: "Minh",
      avatarUrl: null,
    },
    body: "Coffee with Lan this morning.",
    privacy: "friends",
    createdAt: "2026-12-13T08:00:00Z",
    editedAt: null,
    photos: [],
    likeCount: 0,
    likedByMe: false,
    commentCount: 0,
    ...overrides,
  };
}

/** Builds a post photo for tests. Tokens are obviously fake. */
export function makePhoto(id: string, width = 1080, height = 720): PostPhoto {
  const base = `http://localhost:8080/v1/media/post/example-token-${id}`;
  return {
    id,
    feed: { url: `${base}/feed.jpg`, width, height },
    full: { url: `${base}/full.jpg`, width: width * 2, height: height * 2 },
  };
}

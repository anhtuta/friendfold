import type { Post } from "@/lib/api/client";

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
    ...overrides,
  };
}

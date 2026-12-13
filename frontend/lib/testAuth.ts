import type { AuthState } from "@/components/AuthProvider";

/** Signed-out auth state for tests. */
export const signedOutAuth: AuthState = {
  user: null,
  profile: null,
  ready: true,
  connectionFailed: false,
  profileFailed: false,
  refresh: async () => {},
  logout: async () => {},
};

/** Auth state for a signed-in test user with a username. */
export function signedInAuth(id: string, username: string, displayName: string): AuthState {
  return {
    ...signedOutAuth,
    user: { id, email: `${username}@example.com`, emailVerified: true, displayName },
    profile: {
      id,
      username,
      displayName,
      bio: "",
      avatarUrl: null,
      coverUrl: null,
      email: `${username}@example.com`,
      emailVerified: true,
      usernameChangedAt: null,
    },
  };
}

/** Minh, the author in makePost(). */
export const minhAuth = signedInAuth("193848201234567890", "minh", "Minh");

/** Lan, who is not the author. */
export const lanAuth = signedInAuth("193848201234567892", "lan", "Lan");

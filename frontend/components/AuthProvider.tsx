"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";

import {
  apiFetch,
  fetchCurrentUser,
  fetchMyProfile,
  type MeProfile,
  type User,
} from "@/lib/api/client";

export type AuthState = {
  user: User | null;
  profile: MeProfile | null;
  /** Whether we know if the user is signed in. Pages must not redirect before. */
  ready: boolean;
  /** The last attempt to find out failed. `refresh` tries again. */
  connectionFailed: boolean;
  /** The user is known, but their profile could not be loaded. */
  profileFailed: boolean;
  refresh: () => Promise<void>;
  /** Rejects, and keeps the user signed in, if the server did not confirm it. */
  logout: () => Promise<void>;
};

export const AuthContext = createContext<AuthState | null>(null);

export function useAuth(): AuthState {
  const value = useContext(AuthContext);
  if (!value) {
    throw new Error("useAuth must be used within AuthProvider");
  }
  return value;
}

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [profile, setProfile] = useState<MeProfile | null>(null);
  const [ready, setReady] = useState(false);
  const [connectionFailed, setConnectionFailed] = useState(false);
  const [profileFailed, setProfileFailed] = useState(false);
  // Only the newest load or logout may change the state.
  const latest = useRef(0);
  const signedIn = useRef(false);

  const apply = useCallback((nextUser: User | null) => {
    signedIn.current = nextUser !== null;
    setUser(nextUser);
    setProfile((prev) => (prev?.id === nextUser?.id ? prev : null));
    setProfileFailed(false);
    setConnectionFailed(false);
    setReady(true);
  }, []);

  const refresh = useCallback(async () => {
    const run = ++latest.current;
    let nextUser: User | null;
    try {
      nextUser = await fetchCurrentUser();
    } catch {
      // Not a 401, so this says nothing about being signed out. Keep a user we
      // already know; otherwise we cannot tell.
      if (run === latest.current && !signedIn.current) {
        setReady(false);
        setConnectionFailed(true);
      }
      return;
    }
    if (run !== latest.current) {
      return;
    }
    apply(nextUser);
    if (!nextUser) {
      return;
    }
    try {
      const nextProfile = await fetchMyProfile();
      if (run !== latest.current) {
        return;
      }
      if (nextProfile) {
        setProfile(nextProfile);
      } else {
        apply(null); // the session ended in between
      }
    } catch {
      if (run === latest.current) {
        setProfileFailed(true);
      }
    }
  }, [apply]);

  const logout = useCallback(async () => {
    const res = await apiFetch("/v1/auth/logout", { method: "POST" });
    if (!res.ok && res.status !== 401) {
      throw new Error("logout failed");
    }
    latest.current++;
    apply(null);
  }, [apply]);

  useEffect(() => {
    (async () => {
      await refresh();
    })();
  }, [refresh]);

  const value = useMemo(
    () => ({
      user,
      profile,
      ready,
      connectionFailed,
      profileFailed,
      refresh,
      logout,
    }),
    [user, profile, ready, connectionFailed, profileFailed, refresh, logout],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

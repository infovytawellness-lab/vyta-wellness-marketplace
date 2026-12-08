"use client";

import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from "react";
import { api, ApiError } from "@/lib/api";
import { clearSession, loadSession, saveSession, UNAUTHORIZED_EVENT, updateSessionUser } from "@/lib/session";
import type { Account, Session } from "@/lib/types";

type Ctx = {
  ready: boolean;
  session: Session | null;
  user: Account | null;
  signIn: (s: Session) => void;
  signOut: () => Promise<void>;
  setUser: (a: Account) => void;
};

const AuthCtx = createContext<Ctx | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [ready, setReady] = useState(false);
  const [session, setSession] = useState<Session | null>(null);

  useEffect(() => {
    const s = loadSession();
    setSession(s);
    setReady(true);
    if (s) {
      // Re-validate the stored token and refresh the account (GET /auth/me).
      api
        .me()
        .then((user) => {
          updateSessionUser(user);
          setSession((cur) => (cur ? { ...cur, user } : cur));
        })
        .catch((e) => {
          if (!(e instanceof ApiError) || e.status !== 401) return; // offline: keep the session
        });
    }
    const onUnauthorized = () => setSession(null);
    window.addEventListener(UNAUTHORIZED_EVENT, onUnauthorized);
    return () => window.removeEventListener(UNAUTHORIZED_EVENT, onUnauthorized);
  }, []);

  // Expire the session client-side at expires_at.
  useEffect(() => {
    if (!session) return;
    const ms = new Date(session.expires_at).getTime() - Date.now();
    const t = setTimeout(() => {
      clearSession();
      setSession(null);
    }, Math.max(0, Math.min(ms, 2 ** 31 - 1)));
    return () => clearTimeout(t);
  }, [session]);

  const signIn = useCallback((s: Session) => {
    saveSession(s);
    setSession(s);
  }, []);

  const signOut = useCallback(async () => {
    try {
      await api.logout(); // POST /auth/logout revokes the token server-side
    } catch {
      /* already invalid or offline: clear locally anyway */
    }
    clearSession();
    setSession(null);
  }, []);

  const setUser = useCallback((user: Account) => {
    updateSessionUser(user);
    setSession((cur) => (cur ? { ...cur, user } : cur));
  }, []);

  return (
    <AuthCtx.Provider value={{ ready, session, user: session?.user ?? null, signIn, signOut, setUser }}>
      {children}
    </AuthCtx.Provider>
  );
}

export function useAuth() {
  const ctx = useContext(AuthCtx);
  if (!ctx) throw new Error("useAuth must be used inside AuthProvider");
  return ctx;
}

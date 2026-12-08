import type { Account, Session } from "./types";

const KEY = "vyta_admin_session";
export const UNAUTHORIZED_EVENT = "vyta:unauthorized";

export function loadSession(): Session | null {
  if (typeof window === "undefined") return null;
  try {
    const raw = window.localStorage.getItem(KEY);
    if (!raw) return null;
    const s = JSON.parse(raw) as Session;
    if (!s.access_token || new Date(s.expires_at).getTime() <= Date.now()) {
      window.localStorage.removeItem(KEY);
      return null;
    }
    return s;
  } catch {
    return null;
  }
}

export function saveSession(s: Session) {
  window.localStorage.setItem(KEY, JSON.stringify(s));
}

export function updateSessionUser(user: Account) {
  const s = loadSession();
  if (s) saveSession({ ...s, user });
}

export function clearSession() {
  if (typeof window !== "undefined") window.localStorage.removeItem(KEY);
}

export function getToken(): string | null {
  return loadSession()?.access_token ?? null;
}

export function notifyUnauthorized() {
  clearSession();
  window.dispatchEvent(new Event(UNAUTHORIZED_EVENT));
}

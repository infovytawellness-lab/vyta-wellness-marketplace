import { useSyncExternalStore } from "react";
import { create } from "zustand";
import { createJSONStorage, persist } from "zustand/middleware";
import { loginUser, oauthSignIn, registerUser } from "@/lib/api/auth";
import { ApiError, GENERAL_ERROR_MESSAGE, type FieldErrors } from "@/lib/api/client";
import type {
  AuthSession,
  OAuthProvider,
  SignInPayload,
  SignUpPayload,
} from "@/lib/types/auth";

type RequestStatus = "idle" | "loading" | "success" | "error";

interface AuthState {
  registerStatus: RequestStatus;
  /** Message for the whole form, e.g. "Email already taken" or a network error. Null when the API sent field errors. */
  registerError: string | null;
  /** Per-field messages the API sent back, keyed by API field name. */
  registerFieldErrors: FieldErrors;
  /** Email of the account just created, so the sign-in form can greet the user. */
  registeredEmail: string | null;

  loginStatus: RequestStatus;
  /** Message for the whole form, e.g. wrong credentials or a network error. Null when the API sent field errors. */
  loginError: string | null;
  /** Per-field messages the API sent back, keyed by API field name. */
  loginFieldErrors: FieldErrors;

  /** The signed-in session, or null when signed out. Kept in localStorage across reloads. */
  session: AuthSession | null;

  /** Creates the account. Resolves true on success; failures are kept in the state above. */
  register: (payload: SignUpPayload) => Promise<boolean>;
  resetRegister: () => void;
  clearRegisteredEmail: () => void;

  /** Signs in and stores the session. Resolves true on success; failures are kept in the state above. */
  login: (payload: SignInPayload) => Promise<boolean>;
  /**
   * Signs in with an ID token from a provider (e.g. Google) and stores the session.
   * Shares the login status and error with `login`, so the sign-in form shows either.
   */
  socialLogin: (provider: OAuthProvider, idToken: string) => Promise<boolean>;
  resetLogin: () => void;
  /** Forgets the session on this device. */
  clearSession: () => void;
  /** Signs out: forgets the session and removes the "vyta-auth" entry from localStorage. */
  signOut: () => void;
}

const initialRegisterState = {
  registerStatus: "idle",
  registerError: null,
  registerFieldErrors: {},
} satisfies Partial<AuthState>;

const initialLoginState = {
  loginStatus: "idle",
  loginError: null,
  loginFieldErrors: {},
} satisfies Partial<AuthState>;

/** Any thrown value as an ApiError, so the forms always have a message to show. */
const toApiError = (error: unknown) =>
  error instanceof ApiError ? error : new ApiError(GENERAL_ERROR_MESSAGE, 0);

/** Field messages replace the general one: the API's `message` is shown only without `fields`. */
const errorState = (error: unknown) => {
  const apiError = toApiError(error);
  const hasFieldErrors = Object.keys(apiError.fieldErrors).length > 0;
  return {
    message: hasFieldErrors ? null : apiError.message,
    fieldErrors: apiError.fieldErrors,
  };
};

const isExpired = (session: AuthSession) => Date.parse(session.expires_at) <= Date.now();

/**
 * Only `session` is saved. The store reads it back from localStorage as soon as it loads in
 * the browser, while the server always renders signed out: UI that shows the user should
 * render after mount to avoid a hydration mismatch.
 */
export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      ...initialRegisterState,
      registeredEmail: null,
      ...initialLoginState,
      session: null,

      register: async (payload) => {
        // Ignore double submits while a request is in flight.
        if (get().registerStatus === "loading") return false;

        set({ registerStatus: "loading", registerError: null, registerFieldErrors: {} });
        try {
          await registerUser(payload);
          set({ registerStatus: "success", registeredEmail: payload.email });
          return true;
        } catch (error) {
          const { message, fieldErrors } = errorState(error);
          set({
            registerStatus: "error",
            registerError: message,
            registerFieldErrors: fieldErrors,
          });
          return false;
        }
      },

      resetRegister: () => set(initialRegisterState),
      clearRegisteredEmail: () => set({ registeredEmail: null }),

      login: async (payload) => {
        if (get().loginStatus === "loading") return false;

        set({ loginStatus: "loading", loginError: null, loginFieldErrors: {} });
        try {
          const session = await loginUser(payload);
          // The "account created" note has done its job once the user is in.
          set({ ...initialLoginState, loginStatus: "success", session, registeredEmail: null });
          return true;
        } catch (error) {
          const { message, fieldErrors } = errorState(error);
          set({ loginStatus: "error", loginError: message, loginFieldErrors: fieldErrors });
          return false;
        }
      },

      socialLogin: async (provider, idToken) => {
        if (get().loginStatus === "loading") return false;

        set({ loginStatus: "loading", loginError: null, loginFieldErrors: {} });
        try {
          const session = await oauthSignIn(provider, { id_token: idToken });
          set({ ...initialLoginState, loginStatus: "success", session, registeredEmail: null });
          return true;
        } catch (error) {
          // No field to point at here, so a field message becomes the one form message.
          const apiError = toApiError(error);
          const fieldMessage = Object.values(apiError.fieldErrors)[0]?.[0];
          set({ loginStatus: "error", loginError: fieldMessage ?? apiError.message });
          return false;
        }
      },

      resetLogin: () => set(initialLoginState),
      clearSession: () => set({ session: null }),

      signOut: () => {
        set({ ...initialLoginState, session: null });
        // `set` just saved `{ session: null }`: remove the "vyta-auth" key altogether.
        useAuthStore.persist.clearStorage();
      },
    }),
    {
      name: "vyta-auth",
      storage: createJSONStorage(() => localStorage),
      partialize: (state) => ({ session: state.session }),
      // Drop a saved token that has already expired instead of sending it to the API.
      merge: (persisted, current) => {
        const session = (persisted as Partial<AuthState> | undefined)?.session ?? null;
        return { ...current, session: session && !isExpired(session) ? session : null };
      },
    },
  ),
);

/**
 * True when the saved session holds an access token that hasn't expired. Accurate in the browser
 * once the store loads.
 */
export const isSignedIn = () => {
  const { session } = useAuthStore.getState();
  return session !== null && Boolean(session.access_token) && !isExpired(session);
};

/**
 * Hook form of `isSignedIn`, updated on sign-in and sign-out. Renders false on the server and
 * during hydration (the server cannot see localStorage), then the real value, with no mismatch.
 */
export const useIsSignedIn = () =>
  useSyncExternalStore(useAuthStore.subscribe, isSignedIn, () => false);

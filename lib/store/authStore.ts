import { create } from "zustand";
import { registerUser } from "@/lib/api/auth";
import { ApiError, GENERAL_ERROR_MESSAGE, type FieldErrors } from "@/lib/api/client";
import type { SignUpPayload } from "@/lib/types/auth";

type RequestStatus = "idle" | "loading" | "success" | "error";

interface AuthState {
  registerStatus: RequestStatus;
  /** Message for the whole form, e.g. "Email already taken" or a network error. Null when the API sent field errors. */
  registerError: string | null;
  /** Per-field messages the API sent back, keyed by API field name. */
  registerFieldErrors: FieldErrors;
  /** Email of the account just created, so the sign-in form can greet the user. */
  registeredEmail: string | null;

  /** Creates the account. Resolves true on success; failures are kept in the state above. */
  register: (payload: SignUpPayload) => Promise<boolean>;
  resetRegister: () => void;
  clearRegisteredEmail: () => void;
}

const initialRegisterState = {
  registerStatus: "idle",
  registerError: null,
  registerFieldErrors: {},
} satisfies Partial<AuthState>;

export const useAuthStore = create<AuthState>()((set, get) => ({
  ...initialRegisterState,
  registeredEmail: null,

  register: async (payload) => {
    // Ignore double submits while a request is in flight.
    if (get().registerStatus === "loading") return false;

    set({ registerStatus: "loading", registerError: null, registerFieldErrors: {} });
    try {
      await registerUser(payload);
      set({ registerStatus: "success", registeredEmail: payload.email });
      return true;
    } catch (error) {
      const apiError =
        error instanceof ApiError ? error : new ApiError(GENERAL_ERROR_MESSAGE, 0);
      const hasFieldErrors = Object.keys(apiError.fieldErrors).length > 0;
      set({
        registerStatus: "error",
        // Field messages replace the general one: show the API's `message` only without `fields`.
        registerError: hasFieldErrors ? null : apiError.message,
        registerFieldErrors: apiError.fieldErrors,
      });
      return false;
    }
  },

  resetRegister: () => set(initialRegisterState),
  clearRegisteredEmail: () => set({ registeredEmail: null }),
}));

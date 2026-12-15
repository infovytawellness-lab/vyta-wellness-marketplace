import { API_ROUTES } from "@/lib/constants/api";
import type {
  AuthSession,
  OAuthProvider,
  OAuthSignInPayload,
  SignInPayload,
  SignUpPayload,
} from "@/lib/types/auth";
import { apiRequest } from "./client";

/** POST {API base}/api/v1/auth/register */
export const registerUser = (payload: SignUpPayload) =>
  apiRequest<unknown>(API_ROUTES.auth.register, { method: "POST", body: payload });

/** POST {API base}/api/v1/auth/login */
export const loginUser = (payload: SignInPayload) =>
  apiRequest<AuthSession>(API_ROUTES.auth.login, { method: "POST", body: payload });

/** POST {API base}/api/v1/auth/oauth/{provider} */
export const oauthSignIn = (provider: OAuthProvider, payload: OAuthSignInPayload) =>
  apiRequest<AuthSession>(API_ROUTES.auth.oauth(provider), { method: "POST", body: payload });

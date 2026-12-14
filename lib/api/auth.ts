import { API_ROUTES } from "@/lib/constants/api";
import type { SignUpPayload } from "@/lib/types/auth";
import { apiRequest } from "./client";

/** POST {API base}/api/v1/auth/register */
export const registerUser = (payload: SignUpPayload) =>
  apiRequest<unknown>(API_ROUTES.auth.register, { method: "POST", body: payload });

/** Body sent to create an account. Field names match the API (snake_case). */
export interface SignUpPayload {
  first_name: string;
  last_name: string;
  email: string;
  address: string;
  /** Sent as a string, as typed. The API rejects a JSON number here. */
  emirates_id: string;
  phone_number: string;
  username: string;
  password: string;
}

/** Body sent to sign in. The API rejects any other field (e.g. `email`). */
export interface SignInPayload {
  /** Username or email. */
  login: string;
  password: string;
}

/** The signed-in account, as returned by login and GET /api/v1/auth/me. */
export interface AuthUser {
  id: string;
  email: string;
  username: string;
  first_name: string;
  last_name: string;
  address: string;
  phone_number: string;
  emirates_id_on_file: boolean;
  profile_complete: boolean;
  role: string;
}

/** Successful login response. Send the token as `Authorization: Bearer <access_token>`. */
export interface AuthSession {
  access_token: string;
  token_type: string;
  /** ISO 8601 timestamp; the token stops working after it. */
  expires_at: string;
  user: AuthUser;
}

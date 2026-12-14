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

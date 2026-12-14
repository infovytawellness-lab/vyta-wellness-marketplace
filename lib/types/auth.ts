/** Body sent to create an account. Field names match the API (snake_case). */
export interface SignUpPayload {
  first_name: string;
  last_name: string;
  email: string;
  address: string;
  /** 15 digits (784-YYYY-NNNNNNN-N without the dashes); fits safely in a JS number. */
  emirates_id: number;
  phone_number: string;
  username: string;
  password: string;
}

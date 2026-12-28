import { publicEnv, serverEnv } from "@/lib/config/env";

/** How long the browser waits for the API before giving up. */
const TIMEOUT_MS = 15_000;

/** Shown when the request gets no usable answer: timeout, connection failure, unexpected error. */
export const GENERAL_ERROR_MESSAGE = "Something went wrong. Please try again.";

/** Field name -> messages, as returned by the API for a rejected request. */
export type FieldErrors = Record<string, string[]>;

/** A failed API call, with a message fit to show the user. */
export class ApiError extends Error {
  constructor(
    message: string,
    /** HTTP status, or 0 when the request never got a response (network error, timeout). */
    readonly status: number,
    readonly fieldErrors: FieldErrors = {},
    /** The API's machine-readable code, e.g. "validation_failed". */
    readonly code?: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

/**
 * Joins the API base URL and an endpoint path, e.g. http://host:port + /api/v1/auth/register.
 * Server code uses API_BASE_URL when it's set; the browser always uses NEXT_PUBLIC_API_BASE_URL.
 */
export const apiUrl = (path: string) => {
  const baseUrl = typeof window === "undefined" ? serverEnv.apiBaseUrl : publicEnv.apiBaseUrl;
  return `${baseUrl.replace(/\/+$/, "")}${path}`;
};

/** The API's error body. */
interface ApiErrorBody {
  error?: {
    code?: string;
    message?: string;
    /** Field name (as sent in the request) -> message. */
    fields?: Record<string, string>;
  };
}

const isObject = (value: unknown): value is Record<string, unknown> =>
  typeof value === "object" && value !== null && !Array.isArray(value);

/**
 * Turns the API's error body into an ApiError, keeping its messages word for word:
 * { "error": { "code", "message", "fields": { "email": "must be a valid email address" } } }
 */
const parseErrorBody = (body: unknown, status: number): ApiError => {
  const error = isObject(body) ? (body as ApiErrorBody).error : undefined;

  const fieldErrors: FieldErrors = {};
  if (isObject(error?.fields)) {
    for (const [field, message] of Object.entries(error.fields)) {
      if (typeof message === "string" && message) fieldErrors[field] = [message];
    }
  }

  // Only when the body has no message of its own (e.g. a proxy's HTML error page).
  const fallback =
    status >= 500
      ? "Something went wrong on our side. Please try again."
      : "The request could not be completed.";
  const message = typeof error?.message === "string" && error.message ? error.message : fallback;

  return new ApiError(message, status, fieldErrors, error?.code);
};

/** Sends JSON to the API and returns the JSON response; throws ApiError on any failure. */
export const apiRequest = async <TResponse>(
  path: string,
  init: Omit<RequestInit, "body"> & { body?: unknown } = {},
): Promise<TResponse> => {
  const { body, headers, ...rest } = init;
  // Outside the try, so a missing base URL isn't reported as a connection failure.
  const url = apiUrl(path);

  let response: Response;
  try {
    response = await fetch(url, {
      ...rest,
      headers: {
        Accept: "application/json",
        ...(body !== undefined && { "Content-Type": "application/json" }),
        ...headers,
      },
      body: body === undefined ? undefined : JSON.stringify(body),
      signal: rest.signal ?? AbortSignal.timeout(TIMEOUT_MS),
    });
  } catch {
    // Timeout or connection failure: no response to read, so one general message.
    throw new ApiError(GENERAL_ERROR_MESSAGE, 0);
  }

  const text = await response.text();
  let data: unknown = undefined;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = text;
    }
  }

  if (!response.ok) throw parseErrorBody(data, response.status);
  return data as TResponse;
};

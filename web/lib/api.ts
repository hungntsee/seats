// One place that knows how to call the API and how to read its errors.

// Empty under compose: requests go to /api/... on this origin, which
// next.config.ts proxies to the API. Set only if the API is hosted elsewhere.
const base = process.env.NEXT_PUBLIC_API_BASE_URL ?? "";

/** An RFC 9457 problem document, which is what every API error looks like. */
export type Problem = {
  type: string;
  title: string;
  status: number;
  detail?: string;
  code?: string;
  errors?: Record<string, string>;
};

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly fields?: Record<string, string>;

  constructor(problem: Problem) {
    super(problem.detail || problem.title || "Something went wrong.");
    this.status = problem.status;
    this.code = problem.code ?? "error";
    this.fields = problem.errors;
  }
}

/** One seat or one spot in the queue. The API never names who holds it. */
export type Place = { position: number };

export type EventView = {
  id: string;
  title: string;
  startsAt: string;
  capacity: number;
  seatsLeft: number;
  seatsTaken: number;
  seatsOnHold: number;
  hasStarted: boolean;
  confirmed: Place[];
  waitlist: Place[];
};

export type SignupResult = {
  signupId: string;
  status: "held" | "queued";
  seatsLeft: number;
  expiresAt?: string;
  waitlistPosition?: number;
  message: string;
};

export type VerifyResult = {
  signupId: string;
  status: "confirmed" | "waitlisted";
  seatsLeft: number;
  waitlistPosition?: number;
  message: string;
};

export type CancelResult = {
  status: string;
  seatsLeft: number;
  promotedCount: number;
  message: string;
};

type Options = { method?: "GET" | "POST"; body?: unknown; idempotencyKey?: string };

async function call<T>(path: string, options: Options = {}): Promise<T> {
  const headers: Record<string, string> = {};
  if (options.body !== undefined) {
    headers["Content-Type"] = "application/json";
  }
  // A retried POST returns the first answer instead of taking a second seat.
  if (options.idempotencyKey) {
    headers["Idempotency-Key"] = options.idempotencyKey;
  }

  const response = await fetch(`${base}${path}`, {
    method: options.method ?? "GET",
    headers,
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
    cache: "no-store",
  });

  if (!response.ok) {
    let problem: Problem = {
      type: "about:blank",
      title: "Request failed",
      status: response.status,
      detail: "Something went wrong. Please try again.",
    };
    try {
      problem = { ...problem, ...((await response.json()) as Problem) };
    } catch {
      // A proxy or a cold start can answer with something that is not JSON.
    }
    throw new ApiError(problem);
  }

  if (response.status === 204) {
    return undefined as T;
  }
  return (await response.json()) as T;
}

/** A key for one logical attempt, so a double click cannot take two seats. */
export function newIdempotencyKey(): string {
  if (typeof crypto !== "undefined" && "randomUUID" in crypto) {
    return crypto.randomUUID();
  }
  return `${Date.now()}-${Math.random().toString(36).slice(2)}`;
}

export const api = {
  createEvent: (body: { title: string; startsAt: string; capacity: number }, idempotencyKey: string) =>
    call<{ id: string }>("/api/v1/events", { method: "POST", body, idempotencyKey }),

  getEvent: (id: string) => call<EventView>(`/api/v1/events/${id}`),

  signUp: (eventId: string, body: { name: string; email: string }, idempotencyKey: string) =>
    call<SignupResult>(`/api/v1/events/${eventId}/signups`, { method: "POST", body, idempotencyKey }),

  verify: (signupId: string, code: string) =>
    call<VerifyResult>(`/api/v1/signups/${signupId}/verify`, { method: "POST", body: { code } }),

  resend: (signupId: string) =>
    call<{ message: string }>(`/api/v1/signups/${signupId}/resend`, { method: "POST", body: {} }),

  requestCancel: (eventId: string, email: string) =>
    call<{ message: string }>(`/api/v1/events/${eventId}/cancel/request`, { method: "POST", body: { email } }),

  confirmCancel: (eventId: string, email: string, code: string) =>
    call<CancelResult>(`/api/v1/events/${eventId}/cancel/verify`, { method: "POST", body: { email, code } }),
};

/** The id of the event the API seeds, linked from the home page. */
export const DEMO_EVENT_ID = "11111111-1111-4111-8111-111111111111";

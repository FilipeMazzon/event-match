import type {
  AuthResponse,
  CreateEventInput,
  Direction,
  EventSummary,
  HostApplication,
  HostApplicationStatus,
  Match,
  Person,
  ProfileInput,
  SwipeResult,
  User,
} from "./types";

const TOKEN_KEY = "eventmatch.token";

/** Dispatched on window when the API rejects the stored token. */
export const LOGOUT_EVENT = "eventmatch:logout";

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

export const tokenStore = {
  get(): string | null {
    return typeof window === "undefined" ? null : window.localStorage.getItem(TOKEN_KEY);
  },
  set(token: string) {
    window.localStorage.setItem(TOKEN_KEY, token);
  },
  clear() {
    window.localStorage.removeItem(TOKEN_KEY);
  },
};

async function request<T>(path: string, options: { method?: string; body?: unknown } = {}): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json" };
  const token = tokenStore.get();
  if (token) headers.Authorization = `Bearer ${token}`;
  if (options.body !== undefined) headers["Content-Type"] = "application/json";

  let res: Response;
  try {
    res = await fetch(`/api${path}`, {
      method: options.method ?? "GET",
      headers,
      body: options.body !== undefined ? JSON.stringify(options.body) : undefined,
    });
  } catch {
    throw new ApiError(0, "network_error", "Cannot reach the server. Check your connection.");
  }

  const data = await res.json().catch(() => null);
  if (!res.ok) {
    if (res.status === 401 && token) {
      tokenStore.clear();
      window.dispatchEvent(new Event(LOGOUT_EVENT));
    }
    const message =
      data?.error?.message ??
      (res.status >= 500 ? "The API is unavailable. Is the Go server running on :8080?" : `Request failed (${res.status})`);
    throw new ApiError(res.status, data?.error?.code ?? "unknown_error", message);
  }
  return data as T;
}

const id = (value: string) => encodeURIComponent(value);

export const api = {
  // Identity & onboarding
  register: (email: string, password: string) =>
    request<AuthResponse>("/auth/register", { method: "POST", body: { email, password } }),
  login: (email: string, password: string) =>
    request<AuthResponse>("/auth/login", { method: "POST", body: { email, password } }),
  me: () => request<User>("/me"),
  saveProfile: (input: ProfileInput) => request<User>("/me/profile", { method: "PUT", body: input }),

  // Events
  events: () => request<EventSummary[]>("/events"),
  hostedEvents: () => request<EventSummary[]>("/events/hosted"),
  event: (eventId: string) => request<EventSummary>(`/events/${id(eventId)}`),
  createEvent: (input: CreateEventInput) => request<EventSummary>("/events", { method: "POST", body: input }),
  joinEvent: (eventId: string) => request<EventSummary>(`/events/${id(eventId)}/attendance`, { method: "POST" }),
  leaveEvent: (eventId: string) => request<EventSummary>(`/events/${id(eventId)}/attendance`, { method: "DELETE" }),

  // Matching
  pool: (eventId: string) => request<Person[]>(`/events/${id(eventId)}/pool`),
  swipe: (eventId: string, targetId: string, direction: Direction) =>
    request<SwipeResult>(`/events/${id(eventId)}/swipes`, { method: "POST", body: { targetId, direction } }),
  matches: () => request<Match[]>("/matches"),

  // Hosting
  applyForHost: (motivation: string) =>
    request<HostApplication>("/host-applications", { method: "POST", body: { motivation } }),
  myHostApplications: () => request<HostApplication[]>("/host-applications/mine"),
  hostApplications: (status: HostApplicationStatus) =>
    request<HostApplication[]>(`/admin/host-applications?status=${status}`),
  approveHostApplication: (applicationId: string, note: string) =>
    request<HostApplication>(`/admin/host-applications/${id(applicationId)}/approve`, { method: "POST", body: { note } }),
  rejectHostApplication: (applicationId: string, note: string) =>
    request<HostApplication>(`/admin/host-applications/${id(applicationId)}/reject`, { method: "POST", body: { note } }),
};

export function errorMessage(err: unknown): string {
  return err instanceof Error ? err.message : "Something went wrong";
}


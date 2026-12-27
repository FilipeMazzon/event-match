import type { User } from "./types";

/** Where a signed-in user lands: the events, or the onboarding until they have a profile (admins can moderate without one). */
export function homePath(user: User): string {
  if (user.onboarded) return "/events";
  return user.role === "admin" ? "/admin" : "/onboarding";
}

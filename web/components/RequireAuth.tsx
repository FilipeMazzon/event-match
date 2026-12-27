"use client";

import { useEffect, type ReactNode } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "./AuthProvider";
import type { Role, User } from "@/lib/types";

interface Props {
  children: (user: User) => ReactNode;
  /** Restricts the page to these roles. */
  roles?: Role[];
  /** Sends users without a completed profile to the onboarding (all of them, or those matching the predicate). */
  requireOnboarding?: boolean | ((user: User) => boolean);
}

/** Client-side guard: redirects anonymous users to /login and new users to /onboarding. */
export function RequireAuth({ children, roles, requireOnboarding = true }: Props) {
  const { user, loading } = useAuth();
  const router = useRouter();

  const needsOnboarding = (u: User) =>
    !u.onboarded && (typeof requireOnboarding === "function" ? requireOnboarding(u) : requireOnboarding);

  const redirectTo = loading
    ? null
    : !user
      ? "/login"
      : needsOnboarding(user)
        ? "/onboarding"
        : null;

  useEffect(() => {
    if (redirectTo) router.replace(redirectTo);
  }, [redirectTo, router]);

  if (loading || redirectTo || !user) {
    return <div className="center muted">Loading…</div>;
  }
  if (roles && !roles.includes(user.role)) {
    return (
      <div className="card">
        <h2>Not allowed</h2>
        <p className="muted">You don&apos;t have access to this page.</p>
      </div>
    );
  }
  return <>{children(user)}</>;
}


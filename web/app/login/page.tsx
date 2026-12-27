"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState, type FormEvent } from "react";
import { useAuth } from "@/components/AuthProvider";
import { errorMessage } from "@/lib/api";
import { homePath } from "@/lib/routes";

const showDemoHint = process.env.NODE_ENV !== "production";

export default function LoginPage() {
  const { user, loading, login } = useAuth();
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    if (!loading && user) router.replace(homePath(user));
  }, [loading, user, router]);

  async function submit(e: FormEvent) {
    e.preventDefault();
    setSubmitting(true);
    setError(null);
    try {
      await login(email, password); // the effect above redirects
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="card auth-card stack">
      <div>
        <h1>Welcome back</h1>
        <p className="muted">Log in to see who&apos;s going to your next event.</p>
      </div>
      {error && <div className="alert alert-error">{error}</div>}
      <form className="stack" onSubmit={submit}>
        <div className="field">
          <label htmlFor="email">Email</label>
          <input
            id="email"
            type="email"
            className="input"
            autoComplete="email"
            required
            value={email}
            onChange={(e) => setEmail(e.target.value)}
          />
        </div>
        <div className="field">
          <label htmlFor="password">Password</label>
          <input
            id="password"
            type="password"
            className="input"
            autoComplete="current-password"
            required
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        </div>
        <button className="btn btn-primary btn-block" disabled={submitting}>
          {submitting ? "Logging in…" : "Log in"}
        </button>
      </form>
      <p className="muted small">
        No account yet? <Link href="/register" className="link">Sign up</Link>
      </p>
      {showDemoHint && (
        <div className="alert alert-info small">
          Demo accounts: <code>alex@eventmatch.local</code> / <code>password123</code> (user),{" "}
          <code>host@eventmatch.local</code> / <code>password123</code> (host),{" "}
          <code>admin@eventmatch.local</code> / <code>admin12345</code> (admin)
        </div>
      )}
    </div>
  );
}


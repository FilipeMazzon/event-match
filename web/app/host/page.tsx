"use client";

import { useEffect, useState, type ChangeEvent, type FormEvent } from "react";
import { useAuth } from "@/components/AuthProvider";
import { PhaseBadge } from "@/components/EventCard";
import { RequireAuth } from "@/components/RequireAuth";
import { api, errorMessage } from "@/lib/api";
import { formatDate, formatDateTime, toDateTimeLocal } from "@/lib/format";
import type { EventSummary, HostApplication } from "@/lib/types";

export default function HostPage() {
  const { refresh } = useAuth();

  // Pick up a promotion to host that happened since the user logged in.
  useEffect(() => {
    refresh().catch(() => undefined);
  }, [refresh]);

  // Applying to host needs a profile; hosts and admins can manage events without one.
  return (
    <RequireAuth requireOnboarding={(user) => user.role === "user"}>
      {(user) => (user.role === "user" ? <BecomeHost /> : <HostDashboard />)}
    </RequireAuth>
  );
}

/* ---------- Regular users: apply to become a host ---------- */

function BecomeHost() {
  const [applications, setApplications] = useState<HostApplication[] | null>(null);
  const [motivation, setMotivation] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    api.myHostApplications().then(setApplications).catch((err) => setError(errorMessage(err)));
  }, []);

  const hasPending = applications?.some((a) => a.status === "pending") ?? false;

  async function submit(e: FormEvent) {
    e.preventDefault();
    setSaving(true);
    setError(null);
    try {
      const created = await api.applyForHost(motivation);
      setApplications((list) => [created, ...(list ?? [])]);
      setMotivation("");
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setSaving(false);
    }
  }

  return (
    <>
      <div className="page-header">
        <h1>Become a host</h1>
        <p>Hosts create events for the community. Tell us about the events you want to run and an admin will review it.</p>
      </div>
      {error && <div className="alert alert-error" style={{ marginBottom: 16 }}>{error}</div>}
      {applications &&
        (hasPending ? (
          <div className="alert alert-info">Your application is being reviewed. Check back soon!</div>
        ) : (
          <form className="card stack" onSubmit={submit}>
            <div className="field">
              <label htmlFor="motivation">Why do you want to host?</label>
              <textarea
                id="motivation"
                required
                minLength={20}
                maxLength={1000}
                placeholder="I organize indie concerts every month at…"
                value={motivation}
                onChange={(e) => setMotivation(e.target.value)}
              />
              <span className="hint">{motivation.trim().length}/1000 · at least 20 characters</span>
            </div>
            <button className="btn btn-primary" disabled={saving} style={{ alignSelf: "flex-start" }}>
              {saving ? "Sending…" : "Apply to host"}
            </button>
          </form>
        ))}

      {applications && applications.length > 0 && (
        <section className="stack section">
          <h2>Your applications</h2>
          {applications.map((a) => (
            <article key={a.id} className="card stack-sm">
              <div className="row spread">
                <span className="muted small">Sent {formatDate(a.submittedAt)}</span>
                <span className={`badge badge-${a.status}`}>{a.status}</span>
              </div>
              <p style={{ margin: 0 }}>{a.motivation}</p>
              {a.reviewNote && <p className="muted small" style={{ margin: 0 }}>Admin note: {a.reviewNote}</p>}
            </article>
          ))}
        </section>
      )}
    </>
  );
}

/* ---------- Hosts & admins: create and follow events ---------- */

function HostDashboard() {
  const [events, setEvents] = useState<EventSummary[] | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    api.hostedEvents().then(setEvents).catch((err) => setError(errorMessage(err)));
  }, []);

  function onCreated(created: EventSummary) {
    setEvents((list) => [...(list ?? []), created].sort((a, b) => a.startsAt.localeCompare(b.startsAt)));
  }

  return (
    <>
      <div className="page-header">
        <h1>Host dashboard</h1>
        <p>Create events and see how many people are going.</p>
      </div>
      <div className="host-layout">
        <CreateEventForm onCreated={onCreated} />
        <section className="stack">
          <h2>Your events</h2>
          {error && <div className="alert alert-error">{error}</div>}
          {!events ? (
            !error && <p className="muted">Loading…</p>
          ) : events.length === 0 ? (
            <div className="card muted">You haven&apos;t created any events yet.</div>
          ) : (
            events.map((ev) => (
              <article key={ev.id} className="card row spread">
                <div className="stack-sm grow">
                  <PhaseBadge phase={ev.phase} />
                  <h3>{ev.title}</h3>
                  <span className="muted small">
                    📅 {formatDateTime(ev.startsAt)} · 📍 {ev.venue}, {ev.city} · 🎤 {ev.band}
                  </span>
                </div>
                <div className="stat">
                  {ev.attendeeCount}
                  <span className="muted small"> going</span>
                </div>
              </article>
            ))
          )}
        </section>
      </div>
    </>
  );
}

const EMPTY_EVENT = { title: "", band: "", startsAt: "", venue: "", address: "", city: "", description: "" };
type EventForm = typeof EMPTY_EVENT;

function CreateEventForm({ onCreated }: { onCreated(event: EventSummary): void }) {
  const [form, setForm] = useState<EventForm>(EMPTY_EVENT);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const bind = (key: keyof EventForm) => ({
    id: key,
    value: form[key],
    onChange: (e: ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) =>
      setForm((current) => ({ ...current, [key]: e.target.value })),
  });

  async function submit(e: FormEvent) {
    e.preventDefault();
    setError(null);
    setSuccess(null);
    const startsAt = new Date(form.startsAt);
    if (Number.isNaN(startsAt.getTime())) return setError("Pick the date and hour of the event.");

    setSaving(true);
    try {
      const created = await api.createEvent({ ...form, startsAt: startsAt.toISOString() });
      onCreated(created);
      setForm(EMPTY_EVENT);
      setSuccess(`"${created.title}" is now listed on the events page.`);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setSaving(false);
    }
  }

  return (
    <form className="card stack" onSubmit={submit}>
      <h2>New event</h2>
      <div className="field">
        <label htmlFor="title">Title</label>
        <input className="input" required minLength={3} maxLength={100} placeholder="Friday Night Live" {...bind("title")} />
      </div>
      <div className="field">
        <label htmlFor="band">Band</label>
        <input className="input" required maxLength={100} placeholder="The Midnight Owls" {...bind("band")} />
      </div>
      <div className="field">
        <label htmlFor="startsAt">Date &amp; hour</label>
        <input className="input" type="datetime-local" required min={toDateTimeLocal(new Date())} {...bind("startsAt")} />
      </div>
      <div className="field">
        <label htmlFor="venue">Venue</label>
        <input className="input" required maxLength={120} placeholder="The Roxy Club" {...bind("venue")} />
      </div>
      <div className="form-grid">
        <div className="field">
          <label htmlFor="address">Address</label>
          <input className="input" maxLength={200} placeholder="123 Sunset Blvd" {...bind("address")} />
        </div>
        <div className="field">
          <label htmlFor="city">City</label>
          <input className="input" required maxLength={120} placeholder="Los Angeles" {...bind("city")} />
        </div>
      </div>
      <div className="field">
        <label htmlFor="description">Description</label>
        <textarea maxLength={2000} placeholder="Doors open at 8pm…" {...bind("description")} />
      </div>
      {error && <div className="alert alert-error">{error}</div>}
      {success && <div className="alert alert-success">{success}</div>}
      <button className="btn btn-primary" disabled={saving}>
        {saving ? "Creating…" : "Create event"}
      </button>
    </form>
  );
}


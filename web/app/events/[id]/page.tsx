"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { PhaseBadge } from "@/components/EventCard";
import { RequireAuth } from "@/components/RequireAuth";
import { SwipeDeck } from "@/components/SwipeDeck";
import { api, errorMessage } from "@/lib/api";
import { formatDateTime } from "@/lib/format";
import type { EventSummary } from "@/lib/types";

export default function EventPage() {
  const params = useParams<{ id: string }>();
  return <RequireAuth>{() => <EventDetail id={params.id} />}</RequireAuth>;
}

function EventDetail({ id }: { id: string }) {
  const [event, setEvent] = useState<EventSummary | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    api.event(id).then(setEvent).catch((err) => setError(errorMessage(err)));
  }, [id]);

  async function changeAttendance() {
    if (!event) return;
    setBusy(true);
    setError(null);
    try {
      setEvent(await (event.attending ? api.leaveEvent(event.id) : api.joinEvent(event.id)));
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  if (!event) {
    return error ? <div className="alert alert-error">{error}</div> : <p className="muted">Loading…</p>;
  }

  return (
    <div className="event-layout">
      <section className="card stack">
        <Link href="/events" className="muted small">
          ← All events
        </Link>
        <PhaseBadge phase={event.phase} />
        <div>
          <h1>{event.title}</h1>
          <div className="event-band">🎤 {event.band}</div>
        </div>
        <div className="event-meta">
          <span>📅 {formatDateTime(event.startsAt)}</span>
          <span>
            📍 {event.venue}
            {event.address && ` · ${event.address}`} · {event.city}
          </span>
          <span>🎟️ Hosted by {event.hostName}</span>
          <span>👥 {event.attendeeCount} going</span>
        </div>
        {event.description && <p>{event.description}</p>}
        {error && <div className="alert alert-error">{error}</div>}
        {event.phase !== "closed" && (
          <div className="row">
            <button
              className={event.attending ? "btn" : "btn btn-primary"}
              onClick={changeAttendance}
              disabled={busy}
            >
              {event.attending ? "I'm not going anymore" : "I'm going"}
            </button>
          </div>
        )}
        <p className="muted small">Swiping for this event closes {formatDateTime(event.swipingClosesAt)}.</p>
      </section>

      <section>
        {event.phase === "closed" ? (
          <div className="card muted">This event is over. Your matches are waiting in the Matches tab.</div>
        ) : event.attending ? (
          <SwipeDeck eventId={event.id} />
        ) : (
          <div className="card stack text-center">
            <h2>Going?</h2>
            <p className="muted">Join the event to see and swipe the people who&apos;ll be there.</p>
            <button className="btn btn-primary" onClick={changeAttendance} disabled={busy}>
              I&apos;m going
            </button>
          </div>
        )}
      </section>
    </div>
  );
}


"use client";

import { useEffect, useState } from "react";
import { EventCard } from "@/components/EventCard";
import { RequireAuth } from "@/components/RequireAuth";
import { api, errorMessage } from "@/lib/api";
import type { EventSummary } from "@/lib/types";

export default function EventsPage() {
  return <RequireAuth>{() => <EventList />}</RequireAuth>;
}

function EventList() {
  const [events, setEvents] = useState<EventSummary[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busyId, setBusyId] = useState<string | null>(null);

  useEffect(() => {
    api.events().then(setEvents).catch((err) => setError(errorMessage(err)));
  }, []);

  async function changeAttendance(eventId: string, action: (id: string) => Promise<EventSummary>) {
    setBusyId(eventId);
    setError(null);
    try {
      const updated = await action(eventId);
      setEvents((list) => list?.map((e) => (e.id === updated.id ? updated : e)) ?? null);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusyId(null);
    }
  }

  return (
    <>
      <div className="page-header">
        <h1>Upcoming events</h1>
        <p>Say you&apos;re going, then swipe the people who&apos;ll be there. Matches carry across events.</p>
      </div>
      {error && <div className="alert alert-error" style={{ marginBottom: 16 }}>{error}</div>}
      {!events ? (
        <p className="muted">Loading events…</p>
      ) : events.length === 0 ? (
        <div className="card muted">No upcoming events yet. Hosts can create one from the Host page.</div>
      ) : (
        <div className="grid">
          {events.map((ev) => (
            <EventCard
              key={ev.id}
              event={ev}
              busy={busyId === ev.id}
              onJoin={() => changeAttendance(ev.id, api.joinEvent)}
              onLeave={() => changeAttendance(ev.id, api.leaveEvent)}
            />
          ))}
        </div>
      )}
    </>
  );
}


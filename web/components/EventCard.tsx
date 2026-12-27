import Link from "next/link";
import { formatDateTime } from "@/lib/format";
import type { EventPhase, EventSummary } from "@/lib/types";

const PHASE_LABEL: Record<EventPhase, string> = {
  upcoming: "Upcoming",
  live: "● Live now",
  closed: "Closed",
};

export function PhaseBadge({ phase }: { phase: EventPhase }) {
  return <span className={`badge badge-${phase}`}>{PHASE_LABEL[phase]}</span>;
}

interface Props {
  event: EventSummary;
  busy?: boolean;
  onJoin(): void;
  onLeave(): void;
}

export function EventCard({ event, busy, onJoin, onLeave }: Props) {
  return (
    <article className="card event-card">
      <div className="row spread">
        <PhaseBadge phase={event.phase} />
        <span className="muted small">{event.attendeeCount} going</span>
      </div>
      <div>
        <h3>{event.title}</h3>
        <div className="event-band">🎤 {event.band}</div>
      </div>
      <div className="event-meta">
        <span>📅 {formatDateTime(event.startsAt)}</span>
        <span>
          📍 {event.venue}, {event.city}
        </span>
        <span>🎟️ Hosted by {event.hostName}</span>
      </div>
      <div className="row">
        {event.attending ? (
          <>
            <Link href={`/events/${event.id}`} className="btn btn-primary">
              Start swiping
            </Link>
            <button className="btn" onClick={onLeave} disabled={busy}>
              Not going
            </button>
          </>
        ) : (
          <>
            <button className="btn btn-primary" onClick={onJoin} disabled={busy || event.phase === "closed"}>
              I&apos;m going
            </button>
            <Link href={`/events/${event.id}`} className="btn">
              Details
            </Link>
          </>
        )}
      </div>
    </article>
  );
}


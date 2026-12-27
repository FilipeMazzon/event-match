"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { Avatar } from "@/components/Avatar";
import { RequireAuth } from "@/components/RequireAuth";
import { api, errorMessage } from "@/lib/api";
import { formatDate } from "@/lib/format";
import { genderLabel, intentionLabel } from "@/lib/options";
import type { Match } from "@/lib/types";

export default function MatchesPage() {
  return <RequireAuth>{() => <MatchList />}</RequireAuth>;
}

function MatchList() {
  const [matches, setMatches] = useState<Match[] | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    api.matches().then(setMatches).catch((err) => setError(errorMessage(err)));
  }, []);

  return (
    <>
      <div className="page-header">
        <h1>Your matches</h1>
        <p>People who liked you back, at any event.</p>
      </div>
      {error && <div className="alert alert-error">{error}</div>}
      {!matches ? (
        !error && <p className="muted">Loading…</p>
      ) : matches.length === 0 ? (
        <div className="card stack">
          <p className="muted" style={{ margin: 0 }}>
            No matches yet. Join an event and start swiping!
          </p>
          <Link href="/events" className="btn btn-primary" style={{ alignSelf: "flex-start" }}>
            Browse events
          </Link>
        </div>
      ) : (
        <div className="grid">
          {matches.map((m) => (
            <article key={m.id} className="card stack">
              <div className="row">
                <Avatar name={m.partner.displayName} photoUrl={m.partner.photoUrl} />
                <div>
                  <h3>
                    {m.partner.displayName}, {m.partner.age}
                  </h3>
                  <span className="muted small">{genderLabel(m.partner.gender)}</span>
                </div>
              </div>
              {m.partner.bio && <p style={{ margin: 0 }}>{m.partner.bio}</p>}
              <div className="chips">
                {m.partner.sharedIntentions.map((i) => (
                  <span key={i} className="tag highlight">
                    {intentionLabel(i)}
                  </span>
                ))}
                {m.partner.sharedHobbies.map((h) => (
                  <span key={h} className="tag">
                    {h}
                  </span>
                ))}
              </div>
              <p className="muted small" style={{ margin: 0 }}>
                Matched at <Link href={`/events/${m.eventId}`}>{m.eventTitle || "an event"}</Link> ·{" "}
                {formatDate(m.matchedAt)}
              </p>
            </article>
          ))}
        </div>
      )}
    </>
  );
}


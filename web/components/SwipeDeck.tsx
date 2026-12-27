"use client";

import Link from "next/link";
import { useCallback, useEffect, useRef, useState, type PointerEvent } from "react";
import { api, errorMessage } from "@/lib/api";
import { formatDate } from "@/lib/format";
import { genderLabel, intentionLabel } from "@/lib/options";
import type { Direction, Match, Person } from "@/lib/types";
import { Avatar } from "./Avatar";

const SWIPE_ANIMATION_MS = 250;
/** How far a card has to be dragged (in px) to count as a swipe. */
const DRAG_THRESHOLD_PX = 100;

/** The swipe deck of an event: like (→) or dislike (←) the attendees in your pool. */
export function SwipeDeck({ eventId }: { eventId: string }) {
  const [pool, setPool] = useState<Person[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [leaving, setLeaving] = useState<Direction | null>(null);
  const [match, setMatch] = useState<Match | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  const load = useCallback(() => {
    setError(null);
    setPool(null);
    api.pool(eventId).then(setPool).catch((err) => setError(errorMessage(err)));
  }, [eventId]);

  useEffect(load, [load]);

  const current = pool?.[0];
  const busy = useRef(false); // prevents double swipes before React re-renders

  const swipe = useCallback(
    async (direction: Direction) => {
      if (!current || busy.current) return;
      busy.current = true;
      setLeaving(direction);
      setNotice(null);
      try {
        const [result] = await Promise.all([
          api.swipe(eventId, current.id, direction),
          new Promise((resolve) => setTimeout(resolve, SWIPE_ANIMATION_MS)),
        ]);
        if (result.matched && result.match) setMatch(result.match);
        if (result.returnsToPoolAt) {
          setNotice(`${current.displayName} will be back in your pool on ${formatDate(result.returnsToPoolAt)}.`);
        }
        setPool((list) => list?.filter((p) => p.id !== current.id) ?? null);
      } catch (err) {
        setError(errorMessage(err));
      } finally {
        busy.current = false;
        setLeaving(null);
      }
    },
    [current, eventId],
  );

  useEffect(() => {
    function onKeyDown(e: globalThis.KeyboardEvent) {
      if (e.repeat) return;
      if (match) {
        if (e.key === "Escape") setMatch(null);
        return;
      }
      if (e.key === "ArrowLeft") swipe("dislike");
      if (e.key === "ArrowRight") swipe("like");
    }
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [swipe, match]);

  if (error) {
    return (
      <div className="stack">
        <div className="alert alert-error">{error}</div>
        <button className="btn" onClick={load}>
          Try again
        </button>
      </div>
    );
  }
  if (!pool) return <p className="muted center">Finding people…</p>;

  return (
    <div className="deck">
      {notice && <div className="alert alert-info small">{notice}</div>}
      {current ? (
        <>
          <PersonCard key={current.id} person={current} leaving={leaving} onSwipe={swipe} />
          <div className="swipe-actions">
            <button
              className="swipe-btn dislike"
              aria-label="Dislike"
              onClick={() => swipe("dislike")}
              disabled={!!leaving}
            >
              ✕
            </button>
            <button className="swipe-btn like" aria-label="Like" onClick={() => swipe("like")} disabled={!!leaving}>
              ♥
            </button>
          </div>
          <p className="muted small">
            Drag the card or use ← / → keys · {pool.length - 1} more{" "}
            {pool.length - 1 === 1 ? "person" : "people"} after this one
          </p>
        </>
      ) : (
        <div className="card stack text-center">
          <h2>You&apos;re all caught up 🎉</h2>
          <p className="muted">
            Nobody else to swipe at this event right now. New people appear as they join, and people you passed on
            come back after one month.
          </p>
          <button className="btn" onClick={load}>
            Refresh
          </button>
        </div>
      )}
      {match && <MatchModal match={match} onClose={() => setMatch(null)} />}
    </div>
  );
}

interface Drag {
  pointerId: number;
  startX: number;
  dx: number;
}

/** A person in the pool. Drag it (mouse or touch) right to like or left to dislike. */
function PersonCard({
  person,
  leaving,
  onSwipe,
}: {
  person: Person;
  leaving: Direction | null;
  onSwipe(direction: Direction): void;
}) {
  const [drag, setDrag] = useState<Drag | null>(null);

  function onPointerDown(e: PointerEvent<HTMLElement>) {
    if (leaving || !e.isPrimary || e.button !== 0) return;
    e.currentTarget.setPointerCapture(e.pointerId);
    setDrag({ pointerId: e.pointerId, startX: e.clientX, dx: 0 });
  }

  function onPointerMove(e: PointerEvent<HTMLElement>) {
    if (!drag || e.pointerId !== drag.pointerId) return;
    setDrag({ ...drag, dx: e.clientX - drag.startX });
  }

  function onPointerUp(e: PointerEvent<HTMLElement>) {
    if (!drag || e.pointerId !== drag.pointerId) return;
    const dx = e.clientX - drag.startX;
    setDrag(null); // snaps back, or flies out when the swipe below starts
    if (Math.abs(dx) >= DRAG_THRESHOLD_PX) onSwipe(dx > 0 ? "like" : "dislike");
  }

  const dx = drag?.dx ?? 0;
  const state = leaving === "like" ? "leaving-right" : leaving === "dislike" ? "leaving-left" : drag ? "dragging" : "";
  return (
    <article
      className={`swipe-card ${state}`}
      style={drag ? { transform: `translateX(${dx}px) rotate(${dx / 20}deg)`, transition: "none" } : undefined}
      onPointerDown={onPointerDown}
      onPointerMove={onPointerMove}
      onPointerUp={onPointerUp}
      onPointerCancel={() => setDrag(null)}
    >
      <div className="swipe-photo">
        {person.photoUrl ? (
          <img src={person.photoUrl} alt={person.displayName} draggable={false} />
        ) : (
          <span className="initials">{person.displayName.charAt(0).toUpperCase()}</span>
        )}
        {dx !== 0 && (
          <span
            className={`swipe-stamp ${dx > 0 ? "like" : "nope"}`}
            style={{ opacity: Math.min(Math.abs(dx) / DRAG_THRESHOLD_PX, 1) }}
          >
            {dx > 0 ? "Like" : "Nope"}
          </span>
        )}
        <div className="swipe-name">
          {person.displayName}, {person.age}
          <div className="swipe-gender">{genderLabel(person.gender)}</div>
        </div>
      </div>
      <div className="swipe-body">
        {person.bio && <p className="bio">{person.bio}</p>}
        <div className="stack-sm">
          <span className="label small">Looking for</span>
          <div className="chips">
            {person.intentions.map((i) => (
              <span key={i} className={`tag ${person.sharedIntentions.includes(i) ? "highlight" : ""}`}>
                {intentionLabel(i)}
              </span>
            ))}
          </div>
        </div>
        {person.hobbies.length > 0 && (
          <div className="stack-sm">
            <span className="label small">Hobbies</span>
            <div className="chips">
              {person.hobbies.map((h) => (
                <span key={h} className={`tag ${person.sharedHobbies.includes(h) ? "highlight" : ""}`}>
                  {h}
                </span>
              ))}
            </div>
          </div>
        )}
      </div>
    </article>
  );
}

function MatchModal({ match, onClose }: { match: Match; onClose(): void }) {
  return (
    <div className="overlay" role="dialog" aria-modal="true" aria-label="It's a match" onClick={onClose}>
      <div className="card modal stack" onClick={(e) => e.stopPropagation()}>
        <p className="match-title">It&apos;s a match!</p>
        <div className="row center-row">
          <Avatar name={match.partner.displayName} photoUrl={match.partner.photoUrl} size={96} />
        </div>
        <p>
          You and <strong>{match.partner.displayName}</strong> liked each other.
        </p>
        <div className="row center-row">
          <Link href="/matches" className="btn btn-primary">
            See matches
          </Link>
          <button className="btn" onClick={onClose}>
            Keep swiping
          </button>
        </div>
      </div>
    </div>
  );
}

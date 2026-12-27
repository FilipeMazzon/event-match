"use client";

import { useEffect, useState } from "react";
import { RequireAuth } from "@/components/RequireAuth";
import { api, errorMessage } from "@/lib/api";
import { formatDate } from "@/lib/format";
import type { HostApplication, HostApplicationStatus } from "@/lib/types";

const STATUSES: HostApplicationStatus[] = ["pending", "approved", "rejected"];

export default function AdminPage() {
  return (
    <RequireAuth roles={["admin"]} requireOnboarding={false}>
      {() => <HostApplicationReview />}
    </RequireAuth>
  );
}

function HostApplicationReview() {
  const [status, setStatus] = useState<HostApplicationStatus>("pending");
  const [applications, setApplications] = useState<HostApplication[] | null>(null);
  const [notes, setNotes] = useState<Record<string, string>>({});
  const [busyId, setBusyId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    setApplications(null);
    setError(null);
    api
      .hostApplications(status)
      .then((list) => !cancelled && setApplications(list))
      .catch((err) => !cancelled && setError(errorMessage(err)));
    return () => {
      cancelled = true;
    };
  }, [status]);

  async function review(id: string, decision: "approve" | "reject") {
    setBusyId(id);
    setError(null);
    try {
      const note = notes[id] ?? "";
      await (decision === "approve" ? api.approveHostApplication(id, note) : api.rejectHostApplication(id, note));
      setApplications((list) => list?.filter((a) => a.id !== id) ?? null);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusyId(null);
    }
  }

  return (
    <>
      <div className="page-header">
        <h1>Host applications</h1>
        <p>Approved users become hosts and can create events right away.</p>
      </div>
      <div className="tabs">
        {STATUSES.map((s) => (
          <button key={s} className={`chip ${s === status ? "selected" : ""}`} onClick={() => setStatus(s)}>
            {s.charAt(0).toUpperCase() + s.slice(1)}
          </button>
        ))}
      </div>
      {error && <div className="alert alert-error" style={{ marginBottom: 16 }}>{error}</div>}
      {!applications ? (
        !error && <p className="muted">Loading…</p>
      ) : applications.length === 0 ? (
        <div className="card muted">No {status} applications.</div>
      ) : (
        <div className="stack">
          {applications.map((a) => (
            <article key={a.id} className="card stack">
              <div className="row spread">
                <div>
                  <h3>{a.applicantName || "Unnamed user"}</h3>
                  <span className="muted small">
                    {a.applicantEmail} · applied {formatDate(a.submittedAt)}
                  </span>
                </div>
                <span className={`badge badge-${a.status}`}>{a.status}</span>
              </div>
              <p style={{ margin: 0 }}>{a.motivation}</p>
              {a.status === "pending" ? (
                <>
                  <input
                    className="input"
                    placeholder="Optional note to the applicant"
                    maxLength={500}
                    value={notes[a.id] ?? ""}
                    onChange={(e) => setNotes((current) => ({ ...current, [a.id]: e.target.value }))}
                  />
                  <div className="row">
                    <button className="btn btn-success" disabled={busyId === a.id} onClick={() => review(a.id, "approve")}>
                      Approve
                    </button>
                    <button className="btn btn-danger" disabled={busyId === a.id} onClick={() => review(a.id, "reject")}>
                      Reject
                    </button>
                  </div>
                </>
              ) : (
                a.reviewNote && <p className="muted small" style={{ margin: 0 }}>Note: {a.reviewNote}</p>
              )}
            </article>
          ))}
        </div>
      )}
    </>
  );
}


"use client";

import { useState, type FormEvent, type KeyboardEvent } from "react";
import { errorMessage } from "@/lib/api";
import { adultBirthDateLimit } from "@/lib/format";
import { GENDERS, INTENTIONS } from "@/lib/options";
import type { Profile, ProfileInput } from "@/lib/types";

interface Props {
  initial?: Profile;
  submitLabel: string;
  onSubmit(input: ProfileInput): Promise<void>;
}

const MAX_HOBBIES = 15;

function toggle<T>(list: T[], value: T): T[] {
  return list.includes(value) ? list.filter((v) => v !== value) : [...list, value];
}

/** Onboarding / profile form: gender, who you want to match with, what you're looking for, hobbies. */
export function ProfileForm({ initial, submitLabel, onSubmit }: Props) {
  const [form, setForm] = useState<ProfileInput>({
    displayName: initial?.displayName ?? "",
    birthDate: initial?.birthDate ?? "",
    bio: initial?.bio ?? "",
    gender: initial?.gender ?? "",
    interestedIn: initial?.interestedIn ?? [],
    intentions: initial?.intentions ?? [],
    hobbies: initial?.hobbies ?? [],
    photoUrl: initial?.photoUrl ?? "",
  });
  const [hobbyDraft, setHobbyDraft] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  function update<K extends keyof ProfileInput>(key: K, value: ProfileInput[K]) {
    setForm((current) => ({ ...current, [key]: value }));
  }

  function withHobby(hobbies: string[], raw: string): string[] {
    const hobby = raw.trim();
    if (!hobby || hobbies.length >= MAX_HOBBIES) return hobbies;
    if (hobbies.some((h) => h.toLowerCase() === hobby.toLowerCase())) return hobbies;
    return [...hobbies, hobby];
  }

  function addHobby() {
    update("hobbies", withHobby(form.hobbies, hobbyDraft));
    setHobbyDraft("");
  }

  function onHobbyKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === "Enter" || e.key === ",") {
      e.preventDefault();
      addHobby();
    }
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError(null);
    if (!form.gender) return setError("Tell us your gender.");
    if (form.interestedIn.length === 0) return setError("Select at least one gender you want to match with.");
    if (form.intentions.length === 0) return setError("Select at least one thing you're looking for.");

    setSaving(true);
    try {
      await onSubmit({ ...form, hobbies: withHobby(form.hobbies, hobbyDraft) });
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setSaving(false);
    }
  }

  return (
    <form className="card stack profile-form" onSubmit={handleSubmit}>
      <div className="form-grid">
        <div className="field">
          <label htmlFor="displayName">Display name</label>
          <input
            id="displayName"
            className="input"
            required
            minLength={2}
            maxLength={40}
            value={form.displayName}
            onChange={(e) => update("displayName", e.target.value)}
          />
        </div>
        <div className="field">
          <label htmlFor="birthDate">Birth date</label>
          <input
            id="birthDate"
            type="date"
            className="input"
            required
            max={adultBirthDateLimit()}
            value={form.birthDate}
            onChange={(e) => update("birthDate", e.target.value)}
          />
          <span className="hint">You must be 18 or older.</span>
        </div>
      </div>

      <div className="field">
        <span className="label">I am a…</span>
        <div className="chips">
          {GENDERS.map((g) => (
            <button
              key={g.value}
              type="button"
              className={`chip ${form.gender === g.value ? "selected" : ""}`}
              aria-pressed={form.gender === g.value}
              onClick={() => update("gender", g.value)}
            >
              {g.label}
            </button>
          ))}
        </div>
      </div>

      <div className="field">
        <span className="label">I want to match with…</span>
        <div className="chips">
          {GENDERS.map((g) => (
            <button
              key={g.value}
              type="button"
              className={`chip ${form.interestedIn.includes(g.value) ? "selected" : ""}`}
              aria-pressed={form.interestedIn.includes(g.value)}
              onClick={() => update("interestedIn", toggle(form.interestedIn, g.value))}
            >
              {g.label}
            </button>
          ))}
        </div>
        <span className="hint">You only see people who want to match with you too.</span>
      </div>

      <div className="field">
        <span className="label">I&apos;m looking for…</span>
        <div className="chips">
          {INTENTIONS.map((i) => (
            <button
              key={i.value}
              type="button"
              className={`chip ${form.intentions.includes(i.value) ? "selected" : ""}`}
              aria-pressed={form.intentions.includes(i.value)}
              onClick={() => update("intentions", toggle(form.intentions, i.value))}
            >
              {i.emoji} {i.label}
            </button>
          ))}
        </div>
        <span className="hint">You&apos;re shown to people looking for at least one of the same things.</span>
      </div>

      <div className="field">
        <label htmlFor="hobby">Hobbies</label>
        {form.hobbies.length > 0 && (
          <div className="chips">
            {form.hobbies.map((h) => (
              <span key={h} className="tag highlight">
                {h}
                <button
                  type="button"
                  className="tag-remove"
                  aria-label={`Remove ${h}`}
                  onClick={() => update("hobbies", form.hobbies.filter((x) => x !== h))}
                >
                  ×
                </button>
              </span>
            ))}
          </div>
        )}
        <div className="row">
          <input
            id="hobby"
            className="input grow"
            placeholder="e.g. Live music, Hiking, Board games"
            maxLength={30}
            value={hobbyDraft}
            onChange={(e) => setHobbyDraft(e.target.value)}
            onKeyDown={onHobbyKeyDown}
            disabled={form.hobbies.length >= MAX_HOBBIES}
          />
          <button type="button" className="btn" onClick={addHobby} disabled={!hobbyDraft.trim()}>
            Add
          </button>
        </div>
        <span className="hint">Press Enter to add. Up to {MAX_HOBBIES}.</span>
      </div>

      <div className="field">
        <label htmlFor="bio">About me</label>
        <textarea
          id="bio"
          maxLength={500}
          placeholder="Your go-to concert snack, the band you'd travel for…"
          value={form.bio}
          onChange={(e) => update("bio", e.target.value)}
        />
      </div>

      <div className="field">
        <label htmlFor="photoUrl">Photo URL (optional)</label>
        <input
          id="photoUrl"
          type="url"
          className="input"
          placeholder="https://…"
          value={form.photoUrl}
          onChange={(e) => update("photoUrl", e.target.value)}
        />
      </div>

      {error && <div className="alert alert-error">{error}</div>}
      <button className="btn btn-primary" disabled={saving}>
        {saving ? "Saving…" : submitLabel}
      </button>
    </form>
  );
}


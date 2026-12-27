# EventMatch

A dating app for people who go to the same events. Users say which concerts they are going to, swipe the
other attendees and match with them before the first song.

- **Go API** (`cmd/`, `internal/`): REST/JSON, built with Domain-Driven Design.
- **Web app** (`web/`): Next.js (App Router) + React + TypeScript.

## Features

| Who                | Can                                                                                                   |
|--------------------|-------------------------------------------------------------------------------------------------------|
| **User**           | Sign up, onboard (profile), join upcoming events, swipe the attendees, see matches, apply to be a host |
| **Host**           | Everything a user can + create events (date/hour, location, band) and follow attendance               |
| **Admin**          | Everything a host can + approve/reject host applications                                              |

**Onboarding** asks for name, birth date (18+), bio, photo URL, hobbies, and:

- **Gender:** man, woman, trans man, trans woman.
- **Interested in:** any combination of the four genders.
- **Looking for:** hobbies, friendship, dating, casual, serious relationship.

### Matching rules

- You only see people **attending the same event** who are also onboarded.
- Two people are **compatible** when each is interested in the other's gender **and** they share at least one
  "looking for" intention.
- **Likes and matches are cross-event**: if someone liked you at last week's gig and you like them at tonight's
  show, it's a match.
- **Dislikes are cross-event too**: a disliked person disappears from your pool at *every* event and **returns
  to the pool one month later**.
- Liked people and matches never come back to the pool.
- Swiping is open while an event is upcoming or live, and closes 24 hours after it starts.

## Architecture

```
cmd/api                     composition root: config, wiring, admin bootstrap, demo seed, HTTP server
internal/
  domain/                   pure business model, no dependencies on frameworks or storage
    shared/                 IDs, clock, domain events, typed domain errors
    user/                   User aggregate: identity, role (user/host/admin), profile & onboarding
    hosting/                HostApplication aggregate: apply → approve/reject
    event/                  Event aggregate: schedule, details, location, attendance, phases
    matching/               Swipe & Match aggregates + matching policy (compatibility, pool, dislike expiry)
  application/              use cases (Auth, Profile, Hosting, Event, Matching services) and read models
  infrastructure/
    memory/                 in-memory repositories (implement the domain repository ports)
    security/               bcrypt password hashing, JWT (HS256) tokens
    eventbus/               in-process domain event publisher
  interfaces/httpapi/       REST handlers, bearer auth, CORS, logging, panic recovery, error → status mapping
  seed/                     demo data, created through the application services
web/                        Next.js front end
```

- Dependencies point inwards: `interfaces` → `application` → `domain`. Infrastructure implements interfaces
  (ports) declared by the domain/application layers.
- Repositories store aggregate snapshots. To use a real database, implement the same repository interfaces
  (e.g. with Postgres) and wire them in `cmd/api/main.go`.
- Storage is **in memory**: data resets when the API restarts.
- Domain errors carry a kind that maps to HTTP: validation → `422`, not found → `404`, conflict → `409`,
  forbidden → `403`, unauthenticated → `401`.

## Running locally

Requirements: Go 1.27+, Node.js 20.9+.

### 1. API (port 8080)

```bash
go run ./cmd/api
```

| Variable               | Default                  | Description                                                          |
|------------------------|--------------------------|----------------------------------------------------------------------|
| `HTTP_ADDR`            | `:8080`                  | Listen address                                                       |
| `JWT_SECRET`           | random per start         | Token signing secret (≥ 32 chars). Set it so sessions survive restarts |
| `ADMIN_EMAIL`          | `admin@eventmatch.local` | Admin account created on start                                       |
| `ADMIN_PASSWORD`       | `admin12345`             | Admin password (development default, change it)                     |
| `SEED_DEMO`            | `true`                   | Load demo users and events                                           |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:3000`  | Comma-separated origins allowed to call the API directly             |

### 2. Web app (port 3000)

```bash
cd web
npm install
npm run dev
```

Open http://localhost:3000. The web app proxies `/api/*` to the Go API (`API_URL`, default
`http://localhost:8080`, see `web/.env.example`), so both are served from the same origin.

### Demo data

With `SEED_DEMO=true` the API creates two events ("Friday Night Live" in a few hours and "Synthwave Sunset"
next week) and these accounts:

| Account                  | Password      | Role                                                     |
|--------------------------|---------------|----------------------------------------------------------|
| `alex@eventmatch.local`  | `password123` | User — start here                                        |
| `host@eventmatch.local`  | `password123` | Host                                                     |
| `admin@eventmatch.local` | `admin12345`  | Admin (no dating profile; lands on the admin page)       |

Other users (`lucas`, `mateo`, `noah`, `diego`, `sofia`, `valentina`, `ethan`, `maya` `@eventmatch.local`)
also use `password123`. Lucas already liked Alex at Friday Night Live, and Mateo liked her at Synthwave
Sunset, so as Alex, liking Mateo at Friday Night Live shows a cross-event match.

Swipe with the ✕ / ♥ buttons, the ← / → keys, or by dragging the card (mouse or touch).

## REST API

All endpoints are under `/api`. Authenticated endpoints need `Authorization: Bearer <token>`; errors are
returned as `{"error": {"code": "...", "message": "..."}}`.

| Method   | Path                                     | Access               | Body / notes                                                    |
|----------|------------------------------------------|----------------------|-----------------------------------------------------------------|
| `GET`    | `/health`                                | public               |                                                                 |
| `POST`   | `/auth/register`                         | public               | `{email, password}` → `{token, expiresAt, user}`                |
| `POST`   | `/auth/login`                            | public               | `{email, password}` → `{token, expiresAt, user}`                |
| `GET`    | `/me`                                    | signed in            | Current user, role and profile                                  |
| `PUT`    | `/me/profile`                            | signed in            | Onboarding / profile update (see below)                         |
| `POST`   | `/host-applications`                     | onboarded user       | `{motivation}` (20–1000 chars)                                  |
| `GET`    | `/host-applications/mine`                | signed in            | Your applications                                               |
| `GET`    | `/admin/host-applications?status=`       | admin                | `pending` (default), `approved` or `rejected`                   |
| `POST`   | `/admin/host-applications/{id}/approve`  | admin                | `{note?}` — the applicant becomes a host                        |
| `POST`   | `/admin/host-applications/{id}/reject`   | admin                | `{note?}`                                                       |
| `GET`    | `/events`                                | signed in            | Upcoming and live events                                        |
| `POST`   | `/events`                                | host, admin          | `{title, band, startsAt (RFC 3339), venue, city, address?, description?}` |
| `GET`    | `/events/hosted`                         | host, admin          | Events you created                                              |
| `GET`    | `/events/{id}`                           | signed in            |                                                                 |
| `POST`   | `/events/{id}/attendance`                | onboarded user       | Join the event                                                  |
| `DELETE` | `/events/{id}/attendance`                | signed in            | Leave the event                                                 |
| `GET`    | `/events/{id}/pool`                      | attendee             | People you can swipe at this event                              |
| `POST`   | `/events/{id}/swipes`                    | attendee             | `{targetId, direction: "like" \| "dislike"}` → `{matched, match?, returnsToPoolAt?}` |
| `GET`    | `/matches`                               | signed in            | Your matches (with the event where each one happened)           |

Profile body:

```json
{
  "displayName": "Alex",
  "birthDate": "1999-09-14",
  "gender": "woman",
  "interestedIn": ["man", "trans_man"],
  "intentions": ["dating", "serious_relationship"],
  "bio": "Front row or nothing.",
  "hobbies": ["Live music", "Hiking"],
  "photoUrl": "https://example.com/alex.jpg"
}
```

`gender` / `interestedIn`: `man`, `woman`, `trans_man`, `trans_woman`.
`intentions`: `hobbies`, `friendship`, `dating`, `casual`, `serious_relationship`.

## Tests and checks

```bash
go test ./...          # domain + application tests
go vet ./...
cd web && npm run typecheck && npm run build
```

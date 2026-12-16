# Storage, login, and per-user pages (R15)

Progress (lessons done, answers, marks, drill results) is stored behind **one interface on each side**, so changing where it lives is a small change. This file says what exists now, what is only a commented-out stub or design, and the steps to switch each on.

## What works now

| Setting | Where progress lives | Survives |
|---|---|---|
| `PROGRESS_STORE=off` (default for `go run`) | this browser's `localStorage` only | closing the tab, restarting everything; lost if the browser data is cleared |
| `PROGRESS_STORE=file` (default in `docker-compose.yml`) | the Go container's JSON file (`PROGRESS_FILE`, `/tmp/progress.json`), **and** a copy in the browser | a container restart; **not** `docker compose down` or a rebuild (that is intended: ephemeral) |
| `PROGRESS_STORE=memory` | the Go process's memory, and a copy in the browser | until the API restarts |

Switch with one environment variable on the **API** only; the web app asks `/api/health` which store is on and adapts at start-up (no rebuild):

```
PROGRESS_STORE=off docker compose up        # browser only
docker compose up                           # file (the compose default)
```

Behavior worth knowing:
- With the server store on, every change is written to the browser copy first and then sent to the server. If the server is unreachable nothing is lost; the next change or visit sends everything. When both copies exist they are **merged** (nothing from either is dropped; for the same question the copy with more attempts wins).
- Existing browser progress is copied to an empty server store on first load.
- Whose progress it is: a random id the browser makes for itself (`riichi-pro-trainer:client-id`, sent as `X-Client-Id`). **This is not a login.** Anyone who knows an id can read or overwrite that progress. That is acceptable for ephemeral self-study, not for anything else. The server limits ids to 16-64 plain characters, progress to 256 KiB, and the file to 1000 users; progress is never used to build a file path.
- The progress page says which kind of storage is in use.

## The seams (where to swap)

| Concern | Go | Web |
|---|---|---|
| Where progress is kept | `api/store.Store` (`Load`, `Save`, `Delete`, `Kind`); implementations `Memory`, `File`; `Mock` for tests; chosen in `store.Open` | `lib/progress.ts` `ProgressStore`; implementations `LocalStorageProgressStore`, `ApiProgressStore`, `MemoryProgressStore`; chosen in `lib/chooseStore.ts` |
| Who is asking | `api/auth.Authenticator` (`UserFromRequest`); implementation `ClientID`; passed in `cmd/server/main.go` | `lib/auth.ts` `AuthProvider`; implementation `AnonymousAuth` |

`GET /api/progress` answers 204 when nothing is saved yet (not 404, so a new learner sees no red error in the browser console), 200 with the JSON otherwise, 401 for a missing or malformed id, 404 only when the server store is off.

A shared contract test (`TestStoreContract` in `api/store/store_test.go`) runs every Store through the same behavior (isolation between users, copies not aliases, validation, deletion, concurrency under `-race`). A new store is tested by adding one line there.

## Stubs and designs (nothing below is active)

All are fully commented out, so they cannot run by accident, and choosing them is an explicit startup error.

### 1. Persistent database: `api/store/postgres_stub.go`
Postgres through `database/sql` and the pgx driver. Table `progress(user_id text primary key, data jsonb, updated_at timestamptz)`. Progress stays one JSON column, so the web app can change its format without a migration.
Steps: `go get github.com/jackc/pgx/v5`; uncomment the file; in `store/open.go` replace the `postgres` error with `NewPostgres(os.Getenv("DATABASE_URL"))`; create the table; set `PROGRESS_STORE=postgres DATABASE_URL=...`; add the store to `TestStoreContract` (use a throw-away database). Docker: a `db:` service with a volume in `docker-compose.yml` (a commented example is not included; add the official postgres image).

### 2. Hosted free-tier storage: `api/store/hosted_stub.go`
A generic REST client (`GET/PUT/DELETE <base>/<user id>`, bearer key, 5 s timeout) behind the same interface. Which provider, and whether its free tier fits, is **not decided here**; R16's README checks current free-tier terms by web search. The API key belongs in the host's secret settings, never in the repo or the web app. Errors from a hosted store become HTTP 502 and the web app falls back to its browser copy.

### 3. User login: `api/auth/login_stub.go` and `web/lib/auth.ts`
Cookie-session login: tables `users` and `sessions` (token stored as a SHA-256 hash), routes `/api/auth/start`, `/api/auth/callback`, `/api/auth/logout`, `/api/me`, and `SessionAuth` on both sides. Sign-in by emailed one-time link or OpenID Connect (no passwords stored). The file lists a security checklist (cookie flags, Origin check, rate limits, account deletion, one-time import of anonymous progress). Wiring on the web side: `ApiProgressStore` should call `AuthProvider.headers()` instead of building `X-Client-Id` itself (a two-line change, not done yet because there is nothing to switch between).

### 4. Per-user home page: `web/mocks/UserHome.mock.tsx`
A wireframe (phone and desktop), accessibility notes, a commented component that reuses `ProgressOverview`, `nextLesson`, `weakTopics`, and mock progress data for design reviews. The one thing it cannot show yet is activity over time or streaks: progress records carry **no dates** on answers. Adding a `lastAnsweredAt` per question (a version 3 of the progress format, with an upgrade like version 1 to 2) is the prerequisite.

## Known limits
- No rate limiting on `/api/progress`; the file store rewrites the whole file on each save (fine for a few hundred small records, not a database).
- The anonymous id lives in `localStorage`: clearing browser data orphans the server copy.
- Progress is not encrypted at rest and is readable by anyone who knows an id.
- Nothing here has been tested against a real database or hosted service.

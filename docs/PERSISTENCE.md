# Connecting a free-tier database, and enabling login

Today progress is kept in the browser, optionally mirrored in an ephemeral file on the API (`docs/STORAGE.md`). This page is the plan for the next step: a database that survives restarts, then login. **None of it is switched on, and none of it has been run against a real database.** The stubs are comments in the code; this page says what to do with them.

## 1. Free-tier terms I checked (web search, 2026-12-15)

Re-read the linked pages on the day you sign up. Neon's own pages disagreed with each other, which is why the numbers below say which page they came from.

| | Neon (Postgres) | Supabase (Postgres) |
|---|---|---|
| Source | [Neon free plan](https://neon.com/docs/introduction/free-plan), [limits FAQ](https://neon.com/faqs/free-plan-limits-and-quotas) | [Supabase pricing](https://supabase.com/pricing), [project pausing](https://supabase.com/kb/faqs/platform/free-project-pausing) |
| Storage | 1 GB per project (current docs); older pages said 0.5 GB | 500 MB database per project |
| Compute | 100 CU-hours per project per month (current docs); older pages said about 191.9 hours | not stated in what I read |
| Idle behavior | compute scales to zero after 5 idle minutes; the next query waits for it to wake | **projects with low activity over 7 days are paused** and must be resumed by hand in the dashboard |
| Over the limit | writes that pass 1 GB fail; no overage bill on Free | not checked |
| Project count | not checked | 2 active free projects |
| Card required | not checked | not checked |

What this means for this app: progress is a few KB of JSON per learner (the server rejects more than 256 KiB), so storage is not the constraint. Idle behavior is: with Neon the first save after a quiet spell is slow; with Supabase a project nobody touches for a week stops answering until you resume it. Recommended: **Neon**, because scale-to-zero resumes by itself. Either works with the same code, since both speak Postgres.

## 2. Connect a database (Postgres) to the Go API

The code is in `api/store/postgres_stub.go`, fully commented out, and `api/store/open.go` refuses `postgres` until you do this.

1. **Create the database.** Neon: sign up, create a project, copy the connection string from the dashboard's connect dialog. Supabase: create a project, copy the Postgres connection string from its connect page. (I did not check which of Supabase's several connection styles suits a long-running Render service; use the one the dashboard recommends for servers, and test it.) The string looks like `postgres://user:password@host/db?sslmode=require`. Treat it as a password.
2. **Create the table** once, in the provider's SQL editor:
   ```sql
   CREATE TABLE IF NOT EXISTS progress (
       user_id    text        PRIMARY KEY,
       data       jsonb       NOT NULL,
       updated_at timestamptz NOT NULL DEFAULT now()
   );
   ```
3. **Add the driver.** From `api/`: `go get github.com/jackc/pgx/v5`. (Neon's Go guide uses this driver; one Neon page said the newest pgx needs a recent Go, and this repo's `go.mod` is on 1.27, so check `go build` after adding it.)
4. **Uncomment the stub.** In `api/store/postgres_stub.go` remove the leading `// ` from the code (keep the explanatory header comments), add the `import` block it shows, and run `gofmt -w`.
5. **Wire it.** In `api/store/open.go`, split the `"postgres", "hosted"` case so `postgres` returns `NewPostgres(os.Getenv("DATABASE_URL"))`. Also update the "use off, memory, or file" error text.
6. **Test it with the shared contract.** In `api/store/store_test.go` add Postgres to the list `TestStoreContract` runs, pointed at a **throw-away** database (a second Neon branch or project), skipped when `TEST_DATABASE_URL` is unset. It checks isolation, copies, validation, deletion, and concurrency, the same as the file store. Run `go test -race ./store/`.
7. **Configure.** Set `PROGRESS_STORE=postgres` and `DATABASE_URL=...` on the API only:
   - locally: uncomment `DATABASE_URL` in `docker-compose.yml`'s `api` service and export both before `docker compose up`;
   - on Render: Environment tab, mark `DATABASE_URL` as a secret. Never commit it, and never give it to the web app.
8. **Check.** `GET /api/health` should show `"progress":{"store":"postgres",...}`. Answer a question, restart the API (Render: manual deploy), and the progress should come back from the database even with browser data cleared. The web app needs no change: it asks `/api/health` which store is on.

Things to expect:
- **Timeouts.** Each store call is cut off after 3 seconds (`server/progress.go`). A cold Neon wake-up can exceed that, so the first request after idle may return 502; the web app keeps the browser copy and retries on the next change, so nothing is lost. If it bothers you, raise the timeout for the postgres store only.
- **Few connections.** The stub caps the pool at 5 connections because free tiers allow few.
- **Anyone with an id can read that id's row** until login exists (section 4).
- **Backups and deletes.** Free tiers are not backups. `DELETE /api/progress` removes a row; account deletion needs the `users` table from section 4.

### Hosted free-tier storage instead of Postgres

`api/store/hosted_stub.go` is a generic REST client (`GET/PUT/DELETE <base>/<user id>` with a bearer key) and names no provider. Enable it the same way: pick a service that offers a key-value or document API on a free tier, check its terms as in section 1, uncomment the stub, adapt the three request shapes to that service's API, set the key in the host's secret settings, wire `"hosted"` in `open.go`, and add it to `TestStoreContract`. A Postgres service reached through its REST layer is not needed here: the direct connection above is simpler and is covered by the same contract tests.

## 3. Ephemeral options, for reference

`PROGRESS_STORE=file` or `memory` need no account. On Render's free tier they are lost on spin-down, which happens after 15 idle minutes, so they only help during one visit; the learner's browser copy refills the server afterwards (see `docs/STORAGE.md`).

## 4. Enable login

Login replaces the random browser id with an account, so progress follows a person across devices and one person cannot read another's. It **needs a database** (section 2) for users and sessions. The design and security checklist are in `api/auth/login_stub.go`; the web seam is `web/lib/auth.ts`; the page design is `web/mocks/UserHome.mock.tsx`.

1. **Choose a sign-in method.** Recommended: sign in with an existing provider (OpenID Connect, e.g. Google or GitHub), so you store no passwords. The alternative is an emailed one-time link, which needs an email-sending service; I did not look at free tiers for those, so check one before choosing.
2. **Register the app with the provider** and get a client id and secret. Redirect address: `https://<your domain>/api/auth/callback`. Put the secret in the API's secret settings.
3. **Create the tables** from the top of `login_stub.go` (`users`, `sessions`). Sessions store only a hash of the cookie value.
4. **Uncomment and finish** `Session` and the routes (`/api/auth/start`, `/api/auth/callback`, `/api/auth/logout`, `/api/me`). Use `golang.org/x/oauth2` for the provider flow. In `cmd/server/main.go`, pass the session authenticator to `UseProgress` instead of `auth.ClientID{}`.
5. **Cookies behind the proxy.** The browser only talks to the web app, which forwards `/api/*`, so cookies are first-party and no CORS is needed. Set the cookie `HttpOnly`, `Secure`, `SameSite=Lax`. I have not tested that `Set-Cookie` passes unchanged through the Next.js rewrite; test it before relying on it.
6. **Web side.** Uncomment `SessionAuth` in `web/lib/auth.ts`, make `ApiProgressStore` call `AuthProvider.headers()` instead of building `X-Client-Id` itself (the two-line change noted in `docs/STORAGE.md`), and add sign-in and sign-out buttons to the main navigation (keyboard reachable, with an accessible name).
7. **First sign-in import.** Offer to copy the anonymous server copy and the browser copy into the new account, using the merge already in `lib/progress.ts`.
8. **Security checklist before going public** (from the stub): origin check on state-changing requests, rate limits on sign-in and on `/api/progress`, short session expiry, account deletion that removes the user row and its progress, no secrets in the repo.
9. **Per-user home page.** Build it from `web/mocks/UserHome.mock.tsx`. For an "activity over time" or streak view, add a date on each answer first (progress version 3, with an upgrade from version 2) as `docs/STORAGE.md` says.
10. **Privacy.** You will now hold emails. Write a short privacy note and decide how long to keep accounts before you invite others; I have not written one.

## 5. What was not verified

- Nothing here ran against Neon, Supabase, or any sign-in provider.
- The free-tier numbers are from search results on 2026-12-15 and conflict between Neon's old and new pages.
- Supabase's connection-string choice for a server, free-tier card requirements, and email-sending free tiers were not checked.

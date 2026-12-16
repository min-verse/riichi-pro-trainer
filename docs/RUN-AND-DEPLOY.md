# Run locally and deploy for free

Step-by-step run and deploy instructions. For what the app is, see the main README.

- What is built and what is not: `../PROGRESS.md`
- Rules the engine follows (WRC Rules 2025): `docs/RULES.md`; exam topics: `docs/EXAM.md`
- Where progress is stored and how to swap it: `docs/STORAGE.md` and `docs/PERSISTENCE.md`
- One service or two (monorepo decision, single-container how-to): `docs/DECISIONS.md`, `docs/SINGLE-SERVICE.md`
- Accessibility checks: `docs/A11Y.md`; design decisions: `docs/DECISIONS.md`

## 1. Run locally with Docker (recommended)

Needs Docker with Compose. From this folder (`riichi-pro-trainer/`):

```
docker compose up --build
```

Open <http://localhost:3000>. The API is also on <http://localhost:8080/api/health>. Stop with `Ctrl+C`, then `docker compose down`.

Progress storage is chosen with one variable on the API:

```
docker compose up --build                      # file: progress kept in a JSON file inside the API container
PROGRESS_STORE=off docker compose up --build   # browser storage only
```

`file` is ephemeral on purpose: the file is deleted by `docker compose down` (the learner's browser copy is not, and refills the server). Details in `docs/STORAGE.md`.

## 2. Run locally without Docker

Needs Go (the version in `api/go.mod`) and Node 24 with npm.

Terminal 1, the API:

```
cd api
DATA_DIR=../data go run ./cmd/server          # listens on :8080
```

Terminal 2, the web app:

```
cd web
npm ci
npm run dev                                    # http://localhost:3000, forwards /api/* to localhost:8080
```

Optional: `PROGRESS_STORE=file PROGRESS_FILE=/some/path.json` before `go run` turns on the server-side store.

## 3. Tests and checks

```
cd api && go test -race ./...                  # engine, content, server, store, auth
cd web && npm run typecheck && npm test        # types and component/unit tests
python3 scripts/contrast.py                    # WCAG AA color pairs, light and dark
```

The JSON content is validated against the schemas in `../shared/schemas/` with `scripts/validate-schemas.mjs` (needs `npm i ajv ajv-formats` in `scripts/`).

## 4. Deploy for free

Plan: **web on Vercel (Hobby), API on Render (free web service), domain from Cloudflare Registrar, DNS at Cloudflare.** Progress then lives in each learner's browser. For progress that survives restarts, follow `docs/PERSISTENCE.md` afterwards.

Prefer one host? Everything can run as a single service instead: see `docs/SINGLE-SERVICE.md`, and `docs/DECISIONS.md` ("Deployment shape") for why two services is the default.

Why two hosts: the web app is a Next.js app, and the API is a Go binary in a Docker image. Vercel runs Next.js natively but not a long-running Go server in a container; Render runs Docker images.

### What I checked, and when (2026-12-15, by web search)

Free tiers change often. Re-check the linked pages before you rely on any number below.

| Service | What the search results said | Not confirmed |
|---|---|---|
| [Vercel Hobby](https://vercel.com/docs/plans/hobby) | Free, but for **personal, non-commercial use** only ([fair use guidelines](https://vercel.com/docs/limits/fair-use-guidelines)). Passing the usage caps can pause the team. | The exact cap numbers (the pages I could read did not state them) |
| [Render free web service](https://render.com/docs/free) | Spins down after **15 minutes** without traffic; waking takes **about a minute**. 750 free instance hours per workspace per month. Local files are lost on spin-down, redeploy, or restart. No persistent disk on free instances. Free Postgres expires after 30 days (so not used here). Custom domains are for web services and static sites, with free managed TLS ([custom domains](https://render.com/docs/custom-domains)). | That custom domains are allowed on a *free* instance (the results did not say so explicitly); the exact apex-domain record |
| [Cloudflare Registrar](https://www.cloudflare.com/products/registrar/) | Sells domains **at cost** (no markup, renewals at the registry price) and includes free DNS. | The price of any particular `.com`/`.app`/other domain, and which endings it sells. Look up your name on the site. |
| [Neon](https://neon.com/docs/introduction/free-plan), [Supabase](https://supabase.com/pricing) | See `docs/PERSISTENCE.md`. | |

Money: nothing in this plan needs a card **except the domain** (about the registry's yearly price). Hosts may ask for a card to verify an account; read their prompts. A domain is optional: both hosts give you a free `*.vercel.app` and `*.onrender.com` address.

### Step A. Put the code on GitHub

1. Create a GitHub repository and push this repo (the folder that contains `riichi-pro-trainer/`).
2. Both hosts below deploy from it. Note that the app lives in the **sub-folder** `riichi-pro-trainer/`, so each host needs that folder set as its root.

### Step B. Deploy the API on Render

1. Sign up at render.com with your GitHub account. **New > Web Service**, pick the repository.
2. Language/runtime: **Docker**. Instance type: **Free**.
3. Folder settings: the API image is built with `riichi-pro-trainer/` as the build context (it copies `data/` into the image). In the service's settings set the **root directory** to `riichi-pro-trainer` and the **Dockerfile path** to `api/Dockerfile`. (Render's setting names move around; I could not confirm them on the current dashboard, so match them to these two values: context folder `riichi-pro-trainer`, Dockerfile `api/Dockerfile`.)
4. Environment variables:
   - `PROGRESS_STORE` = `off` (browser storage). Use `file` only to try the ephemeral store; it is wiped on every spin-down here. For real persistence see `docs/PERSISTENCE.md`.
   - `PORT` is set by Render. The server reads `PORT`, so you do not need to set it. If Render shows a different port than the one the server logs, set `PORT` explicitly.
5. Health check path: `/api/health`.
6. Create the service. When it is live, open `https://<name>.onrender.com/api/health`. Expect `{"status":"ok", ...}`. Copy the base URL (no trailing slash).

Expect the first request after 15 idle minutes to take about a minute. That is the free-tier trade-off. Do not use pings to keep it awake: Render staff discourage that.

### Step C. Deploy the web app on Vercel

1. Sign up at vercel.com with GitHub. **Add New > Project**, import the repository.
2. **Root Directory:** `riichi-pro-trainer/web`. Framework preset: Next.js (detected).
3. **Environment variable `API_URL`** = the Render base URL from step B (for example `https://riichi-api.onrender.com`). It must be set **before** the build: `next.config.ts` reads it at build time to forward `/api/*` to the API. If you change it later, redeploy.
4. Deploy. Open the `*.vercel.app` address, then `/learn`: the lesson list should appear. The home page is static and does not talk to the API, so it loads even when the API is wrong or asleep; the lesson list, drills, and glossary do talk to it, and show "could not be loaded" if `API_URL` is wrong or the API is still waking up (wait a minute and reload). To check the API directly, open `<render url>/api/health` (health is for you, it is not shown to learners).

Because the browser only talks to the web app (which forwards `/api/*`), no CORS setup is needed.

### Step D. Buy a domain (optional)

1. Create a Cloudflare account. **Domain Registration > Register Domains**, search for a name, buy it. Cost is shown at checkout; renewal is at the same at-cost price (verify at checkout, I did not look up prices).
2. Turn on two-factor sign-in for the account. A domain is worth stealing.
3. Because you bought it at Cloudflare, its DNS is already at Cloudflare (DNS tab).

### Step E. DNS records and going live

1. In Vercel: project > **Settings > Domains** > add `example.com` and `www.example.com` (use your name). Vercel shows the exact records it wants. Typical values from its docs:

| Type | Name | Value | Notes |
|---|---|---|---|
| A | `@` | `76.76.21.21` | Vercel's documented general address; use the value your project page shows if it differs |
| CNAME | `www` | the target shown in your project's Domains page (docs say each project has its own, e.g. `<id>.vercel-dns-017.com`) | |

   In Cloudflare DNS, add them and set **Proxy status: DNS only** (gray cloud) while Vercel verifies and issues its certificate. Remove any `AAAA` record on `@` first, as Vercel advises.
2. Pick one name as the main one and set a redirect from the other in Vercel's Domains settings.
3. Wait for Vercel to show "Valid configuration" (minutes, sometimes longer). HTTPS is issued automatically.
4. Check: `dig a example.com +short` and `dig cname www.example.com +short`.
5. Optional, an API name: you do not need one, because the web app forwards `/api/*`. If you want `api.example.com`, add it in Render > Settings > Custom Domains and create the CNAME to `<name>.onrender.com` that Render shows. Update `API_URL` and redeploy the web app only if you want it to use that name.
6. Going live checklist:
   - Open the site on a phone and a laptop. Do a lesson and a drill.
   - Reload after the API has slept 15 minutes: the first load is slow, then fast.
   - Set a calendar reminder to re-read the free-tier pages above. If a limit changes, the first symptom is a paused project or a surprise bill.

### Step F. Updating

Push to the main branch. Both hosts rebuild from GitHub. Content changes (`data/`) need an API redeploy because the files are copied into the image.

## 5. Not done / not verified

- I did not deploy this to Vercel or Render. The steps above come from their documentation (via search) and from how this repo builds locally; the Docker build is tested only locally.
- Dockerfile path and root directory field names on Render, the Vercel handling of `output: "standalone"`, and the free-instance custom-domain rule are unconfirmed (see the table).
- No rate limiting on the API (see `docs/STORAGE.md`).

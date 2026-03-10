# Recruiting Product: RocketReach → Gem → Talent Map (Serverless)

Single flow: **RocketReach** (Chrome extension) → **Gem** (enrichment via API) → **Talent Map** (globe + org view). This repo is the **serverless app** that runs on your internal apps platform and provides the API + embedded map.

## Flow

1. **RocketReach** – On a RocketReach person search, run **Export to CSV (all pages)** to paginate to the end and collect all profiles. Then click **Export & open in Talent Map**; when prompted, enter the **Gem project or company name** (e.g. Tesla). The extension sends the CSV + project to this app and opens it.
2. **This app** – Opens with the CSV and project pre-filled. It automatically runs **Send to Gem** so candidates are pushed to that Gem project with `autofill: true`. If you open the app manually, paste CSV and type the project name, then click **Send to Gem**.
3. **Project name** – Typing a name (e.g. **Tesla**) finds an existing Gem project or creates one. No dropdown.
4. **Load from Gem** – After 2–5 min (enrichment), click **Load from Gem** (same project name) to pull enriched candidates and build the map.
5. **Talent Map** – Globe and list view by location, department, and tier.

## project.toml

The app is configured via `project.toml` at the repo root:

- **name**: `talent-mapping`
- **enable_postgres**: `true` (platform sets `INSTANCE_CONNECTION_NAME`, `DB_USER`, `DB_NAME`; set `DB_PASSWORD` in Secret Manager for DB auth)
- **enable_secrets**: `true` (Gem API key, DB password via Secret Manager)

For **MySQL** instead of Postgres use `enable_mysql = true` and `enable_postgres = false`. If MySQL doesn't work after that, see **docs/PROJECT_TOML_MYSQL.md**.

## Add app to PATH (optional)

To run the binary or `make` from anywhere:

```bash
# From repo root: install binary into bin/
make install

# Add this repo's bin to PATH (add to ~/.zshrc or ~/.bashrc to persist)
export PATH="$(pwd)/bin:$PATH"
# Now: talent-mapping  (runs the server)
```

Or source the setup script (run from repo root):

```bash
source scripts/setup-path.sh
make install
```

## Deploy on internal apps platform

```bash
# From this directory
apps-platform auth login
apps-platform app deploy
```

- **Secrets:** In GCP Secret Manager create `talent-mapping-gem-api-key` and `talent-mapping-db-password` (see `docs/SECRET_MANAGER_DB_PASSWORD.md`). If not set, users enter API key in the UI and DB save will fail until `DB_PASSWORD` is set.

## API (for extension or other clients)

- **POST /api/pipeline/send**  
  Body: `{ "csv": "...", "gem_project_id": "...", "gem_api_key": "..." }`  
  Pushes candidates to Gem (RocketReach CSV format). Returns `{ "created": N, "message": "..." }`.

- **GET /api/gem/project-by-name?name=...**  
  Find a Gem project by name (case-insensitive) or create one. Returns `{ "project": { "id", "name" } }`. Used so users can type e.g. "Tesla" instead of picking from hundreds of projects.

- **GET /api/gem/pull?project_id=...**  
  Header: `X-Gem-Api-Key: ...` (or pass `gem_api_key` in query if no secret).  
  Returns `{ "candidates": [ ... ] }` (Gem candidate objects). Frontend builds CSV and runs the map.

- **POST /api/inbox**  
  Body: `{ "csv": "...", "project": "..." }`. Stores payload for 10 min, returns `{ "token": "..." }`. Used by the extension to hand off CSV + project so the app can open with `?token=...&project=...` and pre-fill.

- **GET /api/inbox?token=...**  
  Returns `{ "csv", "project" }` once, then deletes the token.

- **GET /api/health**  
  Returns `{ "status": "ok" }`.

- **GET /api/suggest-company**  
  Returns `{ "company": "Tesla", "reason": "..." }` — next company in the 30-day rotation for the daily RocketReach reminder. No auth required.

- **POST /api/searched**  
  Body: `{ "company": "Tesla" }`. Records that this company was searched today so it won’t be suggested again for 30 days. Called by the extension when the user exports to a project.

**Daily reminder rotation:** Set `TALENT_MAPPING_COMPANIES` (comma-separated) to override the default list of companies. Last-searched state is stored under `/tmp` (per instance). After 30 days without a search, a company becomes eligible to be suggested again.

## Pointing the Chrome extension at this app

**Export & open in Talent Map** prompts for a Gem project name, then POSTs the CSV to this app’s **inbox**, gets a one-time token, and opens the app with `?token=...&project=...`. The app pre-fills CSV and project and auto-runs **Send to Gem**.

- **App URL:** Set in extension storage key `talentMapAppUrl` (e.g. `https://talent-mapping.experimental.apps.applied.dev`). Default is in `background.js` as `TALENT_MAP_APP_URL_DEFAULT`. For local dev you can set `talentMapAppUrl` to `http://localhost:3000` (e.g. via a small options page or in the console: `chrome.storage.local.set({ talentMapAppUrl: 'http://localhost:3000' })`).
- **Inbox API:** `POST /api/inbox` body `{ "csv": "...", "project": "..." }` returns `{ "token": "..." }`. `GET /api/inbox?token=...` returns `{ "csv", "project" }` once (then the token is deleted). CORS allows `*`, so the extension background script can call it.

## Local run

```bash
# Optional: set Gem API key for testing
export GEM_API_KEY=your_gem_api_key

go run .
# Or: make run
```

Then open http://localhost:3000 (or set `PORT=8080` to use 8080).

## CSV formats

- **RocketReach (input to Send to Gem):** `Name`, `Title`, `Company`, `LinkedIn URL`, `Email`, `RocketReach URL`.
- **After Load from Gem:** the app builds a CSV with `First Name`, `Last Name`, `Title`, `Company`, `Location`, `LinkedIn URL` for the map parser.

## Repo layout

```
talent-mapping-product/
├── project.toml          # Apps platform config
├── main.go               # Gin server, API routes, static embed
├── internal/
│   ├── api/pipeline.go   # SendToGem, PullFromGem handlers
│   ├── csv/parse.go      # RocketReach CSV parser
│   ├── gem/client.go     # Gem API client
│   └── secrets/          # Gem API key from env or Secret Manager
├── static/               # Embedded Talent Map UI
│   ├── index.html        # Landing + Gem pipeline + map
│   └── js/               # parser, globe2d, world-land
└── docs/
    └── ARCHITECTURE_AND_GEM_INTEGRATION.md
```

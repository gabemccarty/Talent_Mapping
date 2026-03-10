# Export Package for Claude Code

Use this document when opening this project in **Claude Code** (or another AI coding environment). Attach or paste it so the agent has full context.

---

## How to Use This in Claude Code

1. **Open your workspace** in Claude Code with **both** of these folders:
   - `talent-mapping-product` (this repo — serverless app)
   - `chrome_extension` (sibling directory, same parent as `talent-mapping-product`)

2. **Share this file**: Add `EXPORT_FOR_CLAUDE_CODE.md` to the context, or paste the contents into your first message.

3. **Optional**: Say something like: “Use EXPORT_FOR_CLAUDE_CODE.md as the project brief. The codebase is in talent-mapping-product and chrome_extension.”

---

## What This Project Is

**Recruiting pipeline:** RocketReach (Chrome extension) → Gem (API enrichment) → Talent Map (web app).

- **RocketReach**: Person search; extension exports all pages to CSV and can open the Talent Map app with that CSV + a Gem project name.
- **Talent Map app** (this repo): Go backend on Cloud Run. Accepts CSV, sends candidates to Gem, pulls from Gem, and shows a list-only talent map (group by team/title/seniority/location). Also has “Enrich from LinkedIn” (opens LinkedIn profiles in background, extracts data, merges into map).
- **No LinkedIn Recruiter UI**: The extension does **not** inject buttons on LinkedIn search/recruiter pages; only RocketReach and Talent Map flows are active.

---

## Repo Layout

### talent-mapping-product (serverless app)

```
talent-mapping-product/
├── project.toml              # Apps platform / Cloud Run config
├── main.go                   # Gin server, routes, static embed
├── go.mod, go.sum
├── Makefile                  # build, run, deploy
├── README.md
├── EXPORT_FOR_CLAUDE_CODE.md # This file
├── internal/
│   ├── api/
│   │   ├── pipeline.go       # SendToGem, PullFromGem, ListGemProjects, GetOrCreateProjectByName
│   │   ├── inbox.go          # InboxStore, InboxGet (token handoff from extension)
│   │   ├── enriched_batch.go # EnrichedBatchStore, EnrichedBatchGet, EnrichedBatchMerge (LinkedIn enrichment)
│   │   ├── maps.go           # MapsSave, MapsGet (persist talent maps for shareable links)
│   │   └── suggest.go        # SuggestCompany, RecordSearched (daily reminder rotation)
│   ├── store/
│   │   └── store.go          # Postgres: talent_maps table, SaveMap, GetMapBySlug (DATABASE_URL)
│   ├── csv/parse.go          # RocketReach CSV parsing, LinkedInHandle
│   ├── gem/client.go        # Gem API client
│   ├── gem/types.go         # Gem request/response types
│   └── secrets/secrets.go   # Gem API key from env or GCP Secret Manager
├── static/
│   ├── index.html            # Talent Map UI: landing, CSV drop, Gem project input, Load from Gem, Send to Gem, list view, Enrich from LinkedIn
│   └── js/
│       ├── parser.js         # CSV → employeesFlat, inferTier, inferDepartment, group by team/seniority/title/location
│       ├── globe2d.js        # (legacy)
│       └── world-land.js     # (legacy)
└── docs/
    └── ARCHITECTURE_AND_GEM_INTEGRATION.md
```

### chrome_extension (sibling directory)

```
chrome_extension/
├── manifest.json             # MV3; content scripts for RocketReach + LinkedIn profile + Talent Map app
├── background.js              # openTalentMapWithCsv, fetchGemProjects, startLinkedInEnrichment, daily reminder
├── popup.html, popup.js      # Popup: “Open RocketReach person search”
├── content-rocketreach.js     # RocketReach person search: getRowsFromPage, runExport, purple “Export & open in Talent Map”, green “Export to CSV”
├── content-rocketreach-inject.js  # Injected at document_start for RocketReach
├── inject-rocketreach.js      # MAIN world inject for API capture on RocketReach
├── content-recruiter.css     # Shared styles (used by RocketReach content script)
├── content-linkedin-profile.js    # linkedin.com/in/*: extracts profile on linkedinExtractProfile message
├── content-talent-map-app.js # Talent Map app origin: listens for talentMapEnrichRequest, sends startLinkedInEnrichment
├── content-recruiter.js      # EXISTS but NOT in manifest — was for LinkedIn Recruiter search buttons (intentionally removed)
├── content-profile-pdf.js    # EXISTS but NOT in manifest — was for LinkedIn profile PDF (intentionally removed)
├── recruiter-capture/        # Fallback Competitor_Talent_Map if app is unreachable
└── docs/ROCKETREACH-SELECTORS.md
```

---

## Running Locally

**Backend (Talent Map app)**

```bash
cd talent-mapping-product
export GEM_API_KEY=your_gem_api_key   # optional; or use Secret Manager in prod
go run .
# Or: make run
```

- App: http://localhost:8080 (or PORT you set). Root serves `static/index.html`.

**Chrome extension**

1. Open `chrome://extensions/`, enable Developer mode, “Load unpacked”.
2. Select the `chrome_extension` folder.
3. Set extension storage `talentMapAppUrl` to `http://localhost:8080` if you want the purple button to open local app (e.g. in console: `chrome.storage.local.set({ talentMapAppUrl: 'http://localhost:8080' })`).

---

## Deploy (Talent Map app)

```bash
cd talent-mapping-product
apps-platform auth login
apps-platform app deploy
```

- Gem API key: set secret `talent-mapping-gem-api-key` (or `talent-mapping-product-gem-api-key`) in GCP Secret Manager for the deployed project.
- Default app URL used by extension: `https://talent-mapping.experimental.apps.applied.dev` (configurable via `talentMapAppUrl` in extension storage).

---

## Key Flows

1. **RocketReach → Talent Map**
   - User on RocketReach person search → clicks purple “Export & open in Talent Map” → modal: pick/type Gem project name → Continue.
   - Extension paginates, builds CSV, POSTs to app `/api/inbox` with CSV + project, gets token, opens app with `?token=...&project=...`.
   - App GETs `/api/inbox?token=...`, pre-fills CSV and project name; user can click “Send to Gem” then later “Load from Gem” and “Generate Map”.

2. **Load from Gem**
   - User enters project name (or pastes project ID). App resolves via `/api/gem/project-by-name` or uses ID. GET `/api/gem/pull?project_id=...` returns candidates; frontend builds CSV and fills the textarea so “Generate Map” works.

3. **Enrich from LinkedIn**
   - User has a generated map with LinkedIn URLs. Clicks “Enrich from LinkedIn” in the list header. App dispatches `talentMapEnrichRequest` with candidates; `content-talent-map-app.js` sends `startLinkedInEnrichment` to background. Background opens LinkedIn profile tabs in a background tab, `content-linkedin-profile.js` extracts data, POSTs to `/api/enriched-batch`, then opens app with `?enriched_batch=<id>`. App fetches that batch and displays (or merges). App then POSTs to `/api/maps` to persist the map; URL is replaced with `?map=<slug>` so the link is shareable and reusable.

4. **Shareable maps (persistence)**
   - When a map is displayed (from CSV or after enrichment), the app can save it via POST `/api/maps` (body: `company_name`, `profiles`). Backend stores it in Postgres (table `talent_maps`) and returns `slug` and `url`. Frontend replaces the URL with `?map=<slug>`. Anyone opening that link does GET `/api/maps/<slug>` and sees the same map. Requires `DATABASE_URL` to be set; otherwise save returns 503.

5. **Daily reminder**
   - Extension on startup/new tab can show a notification: “Today’s company: X”. Backend `/api/suggest-company` returns next company not searched in 30 days; `/api/searched` records when user exports to a project.

---

## API Summary (Talent Map app)

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/` | GET | Serves Talent Map UI (`static/index.html`) |
| `/api/health` | GET | Health check |
| `/api/inbox` | POST | Body `{ csv, project }` → returns `{ token }` |
| `/api/inbox` | GET | Query `token` → returns `{ csv, project }` once, then deletes |
| `/api/pipeline/send` | POST | Body `{ csv, gem_project_id }` → send candidates to Gem |
| `/api/gem/pull` | GET | Query `project_id` → returns `{ candidates }` |
| `/api/gem/projects` | GET | Returns `{ projects }` (Gem API key from server secret) |
| `/api/gem/project-by-name` | GET | Query `name` → find or create project, returns `{ project: { id, name }, existing }` |
| `/api/enriched-batch` | POST | Body `{ profiles }` → returns `{ batch_id }` |
| `/api/enriched-batch` | GET | Query `batch_id`, `format=csv` → returns batch CSV or JSON |
| `/api/enriched-batch/merge` | POST | Merge current CSV with enriched batch |
| `/api/maps` | POST | Body `{ company_name, slug?, profiles }` → save map to DB, returns `{ id, slug, url }` |
| `/api/maps/:slug` | GET | Load saved map; returns `{ company_name, profiles }` (503 if DATABASE_URL not set) |
| `/api/suggest-company` | GET | Returns `{ company }` for daily reminder |
| `/api/searched` | POST | Body `{ company }` → record searched for rotation |

---

## CSV Formats

- **RocketReach (input):** `Name`, `Title`, `Company`, `LinkedIn URL`, `Email`, `RocketReach URL`.
- **Gem / Load from Gem:** App builds CSV with `First Name`, `Last Name`, `Title`, `Company`, `Location`, `LinkedIn URL` for the map parser.
- **Parser** (`static/js/parser.js`): Expects columns like `Name`/`First Name`/`Last Name`, `Title`, `Company`, `Location`, `LinkedIn`/`LinkedIn URL`; produces `employeesFlat` and supports group-by team, seniority, title, location.

---

## Conventions & Gotchas

- **Gem API key**: Backend reads from env `GEM_API_KEY` or `TALENT_MAPPING_GEM_API_KEY`, or Secret Manager keys `talent-mapping-gem-api-key` / `talent-mapping-product-gem-api-key`. No API key field in the Talent Map UI.
- **CORS**: API routes allow `*` so the extension can call the app.
- **IAP**: If the app is behind Google IAP, extension uses `redirect: 'manual'` on fetch and shows “App requires sign-in” when it gets a redirect to login.
- **Enrich from LinkedIn**: Requires the extension installed and the Talent Map app open on a URL the extension can inject into (localhost or deployed app host). Backend `/api/enriched-batch` is used even when app is broken elsewhere; restoring the flow means fixing app + extension wiring.
- **List-only map**: Globe view was removed; only list view with group-by dropdown (team, seniority, title, location) is used.
- **Persistence / shareable links**: Set `DATABASE_URL` (Postgres connection string) so that “Save & get shareable link” and auto-save after enrichment work. On Cloud Run, the store can build the URL from `INSTANCE_CONNECTION_NAME`, `DB_USER`, `DB_NAME`, and optional `DB_PASSWORD` (or `PGPASSWORD`); set `DB_PASSWORD` via Secret Manager if the DB requires a password. Without a working DB, POST/GET `/api/maps` return 503. Shareable URL format: `/?map=<slug>`.

---

## What “Export to Claude Code” Means Here

- **Include both** `talent-mapping-product` and `chrome_extension` in the same workspace or context.
- **Use this markdown** as the single source of truth for structure, flows, and APIs when asking Claude Code to fix bugs, add features, or refactor.
- **Deploy and secrets**: Deploy is via `apps-platform app deploy`; Gem key is in Secret Manager, not in the repo.

End of export package.

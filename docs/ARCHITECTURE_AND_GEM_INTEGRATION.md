# Architecture Analysis: Auto-Upload to Gem + Workflow Control

**Goal:** RocketReach scrape → automatically upload to Gem → detect when Gem has finished enriching (30s–5min) → download/pull enriched CSV → Talent Map. Plus a single “Talent Map” project in Gem and multi-step workflow control.

**Short answer:** Use the **Gem API** for upload and pull. You do **not** need to automate Gem’s UI or “detect” a CSV download. A **web app with a backend** is the most effective, scalable, and product-ready approach. Extension-only is possible but weaker for long-running workflows and reliability.

---

## 1. Gem API: What You Can Do (No UI Automation)

Gem has a REST API that covers the whole flow.

| Step | Gem API | Notes |
|------|--------|--------|
| **Upload candidates** | `POST /v0/candidates` | Create candidates with `project_ids`, `linked_in_handle`, `first_name`, `last_name`, `title`, `company`, `location`. Use `autofill: true` so Gem enriches from LinkedIn. |
| **Add to “Talent Map” project** | Either include `project_ids` in create, or `PUT /v0/projects/{project_id}/candidates` | One canonical project (e.g. “Talent Map – Inbound”) as the target. |
| **Get enriched list** | `GET /v0/projects/{project_id}/candidates` → then `GET /v0/candidates?candidate_ids=...` (max 20 per request) | Project membership returns `candidate_id` + `added_at`; batch fetch full candidate objects (name, title, location, company, linked_in_handle, etc.). |
| **Rate limits** | 20 req/s, burst 500 | For 500 candidates: ~25s of create calls at 20/s; then paginated reads. |

There is **no** “request CSV export” or “export job” in the API. You don’t need it: you **pull** the same data via “list candidates in project” + “get candidates by ids” and build your own CSV (or JSON) for the Talent Map. No file download from Gem required.

**“When is enrichment done?”**  
The API doesn’t expose an enrichment-status endpoint. Options:

- **Fixed delay:** e.g. wait 2–5 minutes after last create, then pull. Simple and predictable; you can make the delay configurable.
- **Poll for “readiness”:** Pull project candidates periodically; when `location` (or another field) is populated for most rows, consider enrichment done. Depends on Gem’s behavior and can be brittle.
- **User-triggered:** “We’ve sent N candidates to Gem. Click **Load from Gem** when enrichment is done (usually 2–5 min).” Then your app pulls via API and builds the map. No guessing.

For a product, **fixed delay + optional “Load from Gem”** is a good balance: automatic for small batches, user control for large or slow runs.

---

## 2. Consistent “Talent Map” Project in Gem

- In Gem, create a single project (e.g. **“Talent Map – Inbound”** or **“Recruiting Product Pipeline”**).
- Your app stores that **project ID** (per team or per user, from Gem `GET /v0/projects` or one-time setup).
- Every upload from your flow uses that project:
  - Either `POST /v0/candidates` with `project_ids: [talentMapProjectId]`, or
  - Create candidates, then `PUT /v0/projects/{project_id}/candidates` with the new `candidate_ids`.
- No need for the user to pick a project each time; one place for “all candidates we’re mapping.”

---

## 3. Extension vs Web App vs Desktop App

| Criteria | Extension only | Web app (backend) | Desktop app |
|----------|----------------|-------------------|-------------|
| **RocketReach data** | ✅ Best: runs on RR page, scrape + CSV in memory | ✅ User uploads CSV or extension sends to backend | ✅ Can drive browser or accept uploads |
| **Gem upload** | ⚠️ Background can call Gem API (need `host_permissions` for api.gem.com); must store API key in extension | ✅ Backend calls Gem API; API key stored server-side (encrypted) | ✅ App calls Gem API; key stored locally (encrypted) |
| **Wait 30s–5min** | ⚠️ MV3 service worker can sleep; use `chrome.alarms` to “wake and pull” | ✅ Backend job/queue with delay; reliable | ✅ Local timer/thread; reliable |
| **Multi-step control** | ⚠️ Alarms + storage; doable but easy to get wrong | ✅ Queue (e.g. Redis + worker) or serverless; retries, visibility | ✅ Single process; clear state machine |
| **Stored logins** | N/A (user already logged in browser) | N/A for Gem (API key, not login) | Can store session cookies (ToS/security concerns) |
| **Distribution** | Chrome Web Store or unpacked | URL; no install | Installer / auto-update |
| **Go-to-market** | Good for “capture from RR”; weak as only control plane | Best: one dashboard, billing, teams, analytics | Good for “no cloud” or power users |

**Conclusion for a product that could “change the recruiting field”:**

- **Extension:** Keep it as the **best way to get data out of RocketReach** (no RR API). It should send the scraped CSV to **your backend** (or open your web app with the data), not try to own the whole pipeline.
- **Web app + backend:** **Primary control plane.** Handles: receive CSV (from extension or in-app upload) → push to Gem API → wait (delay or user click) → pull from Gem API → build map payload → serve Talent Map in the same app. Manages API keys, project ID, and workflow in one place.
- **Desktop app:** Optional later; for users who don’t want data to touch your server. Same flow locally, with Gem API key stored in the app.

---

## 4. Recommended Architecture: “Recruiting Product” with Gem

```
┌─────────────────┐     ┌──────────────────────────────────────────────────────────┐
│  RocketReach    │     │  Your Web App (SaaS)                                       │
│  (extension     │     │  - Auth (e.g. email or Google)                             │
│   scrapes &     │────▶│  - “Connect Gem” (store API key + Talent Map project ID)   │
│   sends CSV)    │     │  - Pipeline: receive CSV → push to Gem → wait → pull → map  │
└─────────────────┘     │  - Talent Map UI (existing globe + list)                  │
                        └──────────────────────────────────────────────────────────┘
                                         │
                                         ▼
                        ┌──────────────────────────────────────────────────────────┐
                        │  Gem API                                                  │
                        │  - POST /v0/candidates (with project_ids, autofill: true) │
                        │  - GET /v0/projects/{id}/candidates                        │
                        │  - GET /v0/candidates?candidate_ids=...                    │
                        └──────────────────────────────────────────────────────────┘
```

**Flow in detail:**

1. **Setup (once per team):** User connects Gem (API key), picks or creates the “Talent Map” project; you store project ID.
2. **Capture:** User runs the extension on RocketReach → “Export & send to Talent Map” → extension POSTs CSV to your backend (or opens your app with data).
3. **Upload to Gem:** Backend parses CSV; for each row, `POST /v0/candidates` with `project_ids: [talentMapProjectId]`, `linked_in_handle` (from LinkedIn URL), name, title, company, and `autofill: true`. Batch with rate limit (e.g. 20/s).
4. **Wait / “sensor”:**  
   - **Option A:** Backend queues a “pull” job for 2–5 minutes later (configurable).  
   - **Option B:** Show “Sent N candidates to Gem. Enrichment usually takes 2–5 min. Click **Load from Gem** when ready.”  
   - Option A + B: auto-pull after delay and also show “Load from Gem” to re-pull if the user wants fresher data.
5. **Pull from Gem:** When the job runs or user clicks “Load from Gem”: `GET /v0/projects/{project_id}/candidates` (paginated), then batch `GET /v0/candidates?candidate_ids=...` (up to 20 per request). Build a CSV or JSON from the response (name, title, company, location, linked_in_handle, etc.).
6. **Talent Map:** Same as today: feed that payload into your existing map (globe + list). No “download CSV from Gem” step; you never depend on Gem’s UI or CSV export.

**Multi-application workflow control** lives in the backend: a small pipeline (e.g. “received” → “pushing to Gem” → “waiting” → “pulling” → “ready”) with retries and optional webhooks or polling for “map ready” in the UI.

---

## 5. If You Stay Extension-Only (No Backend)

You can still use the Gem API from the extension:

- **Storage:** User pastes Gem API key and (optionally) project ID into extension options; store in `chrome.storage.sync` or `local`.
- **Upload:** Background script parses CSV, calls `POST /v0/candidates` with `fetch()` to `https://api.gem.com` (add to `host_permissions`).
- **Wait:** Use `chrome.alarms.create("pullFromGem", { delayInMinutes: 2 })` (or 5). When the alarm fires, background runs again and calls `GET /v0/projects/.../candidates` and `GET /v0/candidates?candidate_ids=...`, builds CSV, and passes it to the Talent Map tab (e.g. via storage or opening the map URL with the data in the hash or via a message).

**Drawbacks:** API key in the client; MV3 service worker can be killed so alarms are best-effort; no central place for teams, billing, or “last run” visibility; you still need to host the Talent Map somewhere (e.g. as an extension page or a static site). Fine for a personal or internal tool; not ideal as the main go-to-market product.

---

## 6. Stored Logins and Desktop Automation

You asked about “stored logins” and “desktop app with browser access”:

- **Gem:** Use the **API key**, not a stored login. No need to automate the Gem UI; the API covers upload and pull. Storing an API key in your backend (or in a desktop app, encrypted) is the right approach.
- **RocketReach:** There is no public API for “export search results.” So you either scrape with the extension (current approach) or, in a desktop app, use something like Puppeteer/Playwright with the user already logged in. Storing RR credentials to auto-login is a security and ToS risk; better to keep RR as “user logs in, extension runs in that tab.”
- **Desktop app that “has browser access”:** Can orchestrate the same flow (push to Gem API, wait, pull, show map). It doesn’t need to drive the browser for Gem at all; only for RR if you wanted to automate the scrape (e.g. “open RR, run search, export”) — and that’s fragile and credential-heavy. Recommendation: keep RR in the extension; use desktop app only if you want a “no-cloud” option and are okay maintaining a separate client.

---

## 7. Summary

- **Use the Gem API** for upload and for “download” (pull project candidates + batch get full objects). No need to upload a file to Gem’s UI or detect a CSV download.
- **One “Talent Map” project** in Gem: create it once, store its ID in your app, always upload to that project.
- **“Sensor” for “Gem is done”:** No API for enrichment status. Use a **fixed delay** (e.g. 2–5 min) and/or a **“Load from Gem”** button that pulls and refreshes the map.
- **Best path for a product:** **Web app with backend** as the control plane; **extension** for RocketReach capture and “send to app”; **no UI automation** for Gem; optional **desktop app** later for users who don’t want data in your cloud.

Next step: implement the backend pipeline (receive CSV → Gem push → delayed or on-demand pull → Talent Map input) and point the extension at that backend instead of (or in addition to) opening the static map with in-memory CSV.

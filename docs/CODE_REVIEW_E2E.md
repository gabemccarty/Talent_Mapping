# End-to-end code review (Talent Map app + extension + backend)

Review date: run on request. Covers: app flow, backend store/API, Chrome extension, and fixes applied.

---

## 1. Architecture

- **App (Go/Gin):** Serves embedded `static/` (index.html, js, favicon) and `/api/*` routes. Requires `DATABASE_URL` or MySQL env for persistence.
- **Chrome extension:** Content script on the app origin forwards `talentMapEnrichRequest` / `talentMapPauseEnrichment` to the background; background runs LinkedIn enrichment, calls app `POST /append`, `PATCH /start-enrichment`, `PATCH /complete`, `GET /count`.
- **State:** Extension keeps job (urls, index, appUrl, jobSlug) in `chrome.storage.local`. Backend stores full map JSON + `profile_count` per slug. Resume uses server `/count` when storage is missing or slug differs.

---

## 2. Critical paths verified

| Path | Status | Notes |
|------|--------|--------|
| **Enrich from LinkedIn** | OK | No mapSlug → new jobSlug, index 0, append/create map, poll from app. |
| **Resume enrichment** | OK | mapSlug + isResume → load from storage or resumeBySlug (fetch /count, set index, saveProgress). Frontend fetches /count on Resume click to show current count before polling. |
| **Append** | OK | AppendProfilesToMap → GetMapBySlug, merge, SaveMap. Postgres and MySQL both write `profile_count`. |
| **Completion** | OK | Extension calls PATCH /complete; app poll sees company_name !== "Enrichment in progress" and profileCount >= enrichTotalCount after 5s → stop poll, hide Resume/Pause. |
| **Load map by ?map=slug** | OK | GET /api/maps/:slug, apply profiles, show/hide Resume and Pause by slug prefix or company_name. |

---

## 3. Fixes applied this pass

1. **CORS (main.go)**  
   Extension uses `PATCH` for `/start-enrichment` and `/complete`. `Access-Control-Allow-Methods` was `GET, POST, OPTIONS` and could cause preflight failure. **Updated to include `PATCH`.**

2. **ListMaps Postgres (store.go)**  
   List endpoint for Postgres was selecting `data` and parsing JSON for profile count (slow, heavy). **Now selects `COALESCE(profile_count, 0)`** and scans an int, matching MySQL and the updated `saveMapPostgres` that writes `profile_count`.

---

## 4. Backend

- **AppendProfilesToMap:** GetMapBySlug → merge → SaveMap. Safe for concurrent appends per slug (read-modify-write; last write wins).
- **GetMapProfileCount:** MySQL uses `profile_count`; Postgres uses `jsonb_array_length(data)` (still correct if profile_count were ever stale).
- **MapsGetCount:** Returns 503 when `!store.HasDB()`; extension and frontend handle non-OK.
- **MapsAppend:** Returns 503 when no DB; extension shows notification on append failure.

---

## 5. Frontend

- **Resume:** Fetches GET `/api/maps/:slug/count` first, sets `enrichEnrichedCount` and `enrichCountAtStart = 0`, then dispatches `talentMapEnrichRequest` with `isResume: true`. Poll then shows “X of N” from server.
- **Poll:** Uses `enrichCountAtStart == null` to baseline (new run) vs `enrichCountAtStart = 0` (resume). Completion requires `profileCount >= enrichTotalCount` and `pollElapsed >= 5000` ms.
- **Map load:** Resume/Pause visibility: show only when slug starts with `enrich-` or `company_name === 'Enrichment in progress'`; else hide both.

---

## 6. Extension

- **startLinkedInEnrichment:** If mapSlug + isResume, loads from storage; if saved slug matches, runs with `fromAlarm: true` (saved index); else `resumeBySlug` (fetch /count, set index, saveProgress, then ensureFirstTab).
- **resumeBySlug:** Fetches `/count`, sets `index = min(count, urls.length)`, calls `saveProgress` so storage is correct after restart.
- **Append:** Each profile POST to `/append`; 18s timeout then continue; on !r.ok shows “Append failed” notification.
- **Night window:** 23:00–05:00 local: no new tab; alarm at 5am; saveProgress so resume works later.

---

## 7. Edge cases and safeguards

- **No DB:** Append and /count return 503; extension notifies; frontend can show 0 of N on Resume if /count fails.
- **Empty candidates:** Content script sends `ok: false, error: 'No candidates'`.
- **Extension not installed:** Frontend timeout (~6s) shows “Extension did not respond” and retry link.
- **Completion race:** 5s minimum poll time before treating as complete to avoid instant “complete” from stale company_name.
- **Pause:** Sets `enrichmentPaused = true`, clears alarm, remove tab; job remains in storage for “Resume?” notification.

---

## 8. What to watch in production

- **Database:** Ensure `DATABASE_URL` (or MySQL) is set; otherwise nothing persists and Resume/Append will fail or show 0.
- **Large maps:** GET /api/maps/:slug returns full profiles; poll runs every 2.5s. For very large maps consider a lighter poll endpoint (e.g. count + company_name only).
- **Concurrent tabs:** One enrichment job per extension instance; multiple tabs on the app can race; prefer one tab when running enrichment.

---

## 9. Files touched this review

- `main.go`: CORS Allow-Methods includes PATCH.
- `internal/store/store.go`: ListMaps for Postgres uses profile_count column instead of parsing data JSON.

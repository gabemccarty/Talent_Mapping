# Why your UI changes don’t show up

This app **embeds** the `static/` folder into the Go binary **when you build**. The running process serves that embedded copy, not the files on disk.

So after any change to `static/index.html` (or other files in `static/`), you must:

1. **Rebuild the binary** (from the repo root, same folder as `main.go`):
   ```bash
   cd /Users/gabrielmccarty/talent-mapping-product
   go build -o talent-mapping .
   ```
   Or: `make build`

2. **Restart the server**  
   Stop the current process and start the new binary, e.g.:
   ```bash
   ./talent-mapping
   ```
   Or: `make run` (this builds then runs)

3. **Hard-refresh the browser**  
   So the browser doesn’t use a cached copy of the page:
   - **Mac:** Cmd+Shift+R  
   - **Windows/Linux:** Ctrl+Shift+F5 or Ctrl+F5  

If you see **“· UI v2”** next to “Check stored maps (DB)” in the header, you’re on the updated UI (scrollable page, chart legends, Reporting tree tab, Save button fix). If you don’t see it, the running app is still using an old build.

**Deployed (e.g. Cloud Run):** Redeploy after rebuilding so the new binary (with updated static files) is what runs.

---

## Deploy checklist (so you don’t have to redeploy again)

After pulling or changing code:

1. **Backend**  
   - `go build ./...` passes.  
   - DB: `data_version` column exists (added by migration on first run; Postgres: `ALTER TABLE talent_maps ADD COLUMN IF NOT EXISTS data_version`; MySQL: `ALTER TABLE talent_maps ADD COLUMN data_version`).  
   - All map save/load paths use `data_version` (save sends 2, GET returns it, refresh banner when &lt; 2).

2. **Frontend**  
   - Rebuild binary so `static/` (including `index.html`, `parser.js`) is re-embedded.  
   - Hard-refresh browser; confirm “· UI v2” and that refresh-data banner appears on old maps.

3. **Extension**  
   - Reload the extension in `chrome://extensions` after any change to `content-linkedin-profile.js` or `background.js`.  
   - Enrichment sends full `experience` (with `description`), and `email`/`notes` when present.

4. **APIs**  
   - `POST /api/maps` accepts `data_version` (default 2).  
   - `GET /api/maps/:slug` returns `data_version`.  
   - `POST /api/maps/:slug/append` and `PATCH .../complete` unchanged; append sets version 2 when saving.  
   - `EnrichedProfile` / `EnrichedExperience` include `Description`, `Email`, `Notes` so enriched-batch flow preserves them.

---

## Backend detail and enrichment behavior

**Does the backend store enough detail?**  
Yes. Each profile is stored with: `name`, `headline`, `title`, `location`, `about`, `experience[]` (each with `title`, `company`, `duration`, `description` for teams/orgs/reporting text), `skills[]`, `email`, `notes`. The append API and batch API return this full shape.

**Does “Enrich from LinkedIn” really open each profile?**  
Yes. For each LinkedIn URL the extension: (1) opens that URL in a tab, (2) waits for the page to load, (3) waits a “read” delay (5–14 s), (4) asks the content script to scrape the DOM (name, headline, location, about, experience with descriptions, skills), (5) sends that one profile to `POST /api/maps/:slug/append`, (6) closes the tab, (7) waits 22–52 s (plus optional breaks) before opening the next URL. So **each profile is one real page open and one scrape**.

**Why does it “finish” in ~30 seconds for 2000 profiles?**  
It shouldn’t. With the above timing, one profile is roughly 30–60+ seconds. So 2000 profiles would take **many hours** (on the order of 20+ hours with current delays). If you see “Enrichment complete” in tens of seconds:

- The **number of URLs** actually being enriched is likely small. Check the UI: it shows “X of Y profiles enriched”. If **Y** is 3 or 50 instead of 2000, then the CSV LinkedIn column wasn’t detected for most rows (parser looks for headers like `LinkedIn URL`, `LinkedInURL`, `Profile Link`, `Person URL`, etc.). Fix the CSV header to one of those, or add your header in `parser.js` `findColumn` for the LinkedIn URL.
- If you use **Resume**, the backend may already have a high profile count; the extension then sets “next index” from that count and can immediately hit “all done” if that count equals or exceeds the URL list.

So: **backend is detailed; enrichment is one-tab-per-profile; if it completes in seconds, treat it as “only Y profiles were in the queue” and verify Y (and the CSV LinkedIn column) first.**

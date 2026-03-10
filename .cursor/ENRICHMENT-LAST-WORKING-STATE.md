# Enrichment: last known working state (before logo work)

From the thread, the **longest gap** between your prompts was right before you asked to create the logo. The prompt immediately before the logo was: *"also there is no way to 'set company filter' - it only gives the warning, but no action button or dialogue"* — after that we added the company filter modal, then you asked for the icon.

So the **last time enrichment worked** was the state **after** the zip/speed update and **before**:
1. The company filter dialog
2. Any logo/icon/UI placement work

## Logic at that point (transcript line 66 + subsequent fixes)

- **Enrich from LinkedIn:** App sends **only** `{ candidates: withLinkedIn }` — **no** `mapSlug`. Extension treats it as a new run: `jobSlug = 'enrich-' + Date.now() + '-' + random`, builds URLs from candidates, `index = 0`, opens first tab in the same turn (no async resume path).
- **Resume enrichment:** Only that button sends `mapSlug` and `isResume: true`. Extension then loads saved state or fetches `/count` and continues from there.
- **No company filter modal** — click Enrich → optional confirm for few LinkedIn URLs → `runEnrichFromCurrentResult()`.

## Current logic vs that state

| Item | Then | Now | Match? |
|------|------|-----|--------|
| Enrich sends `mapSlug` | No | No (`detail = { candidates }` only) | Yes |
| Company filter dialog | No | Removed | Yes |
| Enrich click → | `runEnrichFromCurrentResult()` | Same | Yes |
| Extension: no mapSlug → | New jobSlug, fresh run, `ensureFirstTab()` | Same; still has `fromExtractAlarm` so cycling continues | Yes |
| Resume sends mapSlug + isResume | Yes | Yes | Yes |

Extra pieces we have now (to avoid regressions) but that didn’t exist then:

- **start-enrichment** (backend + extension): So that when appending to an existing map the UI doesn’t show “complete” from stale `company_name`. For a **new** run we get a new slug; the map doesn’t exist until first append, so the PATCH is a no-op. Harmless.
- **enrichCountAtStart** + “new this run” display: So the counter shows 0, 1, 2… instead of jumping to e.g. 6541/6541 when the map already had profiles.
- **5s poll guard** before showing “Enrichment complete”: Avoids race on first poll.

So the **critical path matches** the last working state; the rest are safeguards.

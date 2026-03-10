# Storage, capacity, and incremental updates

## Is data saved permanently?

Yes. When you save or complete an enrichment, the map is written to the database (MySQL or Postgres). The `talent_maps` table stores one row per map: `slug`, `company_name`, `data` (full JSON of all profiles), `profile_count`, `data_version`, `created_at`. So as long as the DB is backed up and not wiped, your maps are permanent. If you forget to bookmark a page, you can still open a map by slug if you have the URL, or from the landing page if the app lists recent maps.

## Will I run out of DB space? (e.g. 50 maps × 100k+ profiles)

Possibly, depending on your DB server and profile size.

- Each map is one row with a single `data` column containing the entire profiles array as JSON. A profile is on the order of 1–5 KB (name, title, location, about, experience, skills, etc.).
- Rough scale: **100k profiles × ~3 KB ≈ 300 MB per map**. **50 maps × 300 MB ≈ 15 GB** for the `data` column alone, plus indexes and other tables.
- So for 50 maps with 100k+ profiles each, you can hit tens of GB. That may be fine for a dedicated DB with enough disk, but it’s something to plan for.

**Recommendations:**

- Monitor DB size and disk usage as you add large maps.
- Consider archiving or deleting old maps you no longer need.
- A future improvement could be to store profiles in a separate table (one row per profile, keyed by map slug) with compression or to offload old maps to cold storage.

## Re-upload CSV or new scrape: do we start from square one?

**Today: yes for a “new” map.** There is no built-in “merge” or “sync” yet.

- **Re-upload CSV and run “Enrich from LinkedIn”**  
  That starts a **new** map (new slug). It does not merge into an existing map or diff against a previous run.

- **Same company, new scrape (e.g. some people left)**  
  There is no flow that:
  - Takes an existing map by slug, and
  - Compares a new CSV (or new scrape) to that map, and
  - Only enriches new profiles and/or marks departed people without re-enriching everyone.

So today, if you run a fresh scrape of the same company and want an updated map, you effectively start a new enrichment run (new map). You do not get “incremental update” or “diff and adjust” without re-running a long cycle.

**Future state:** A “Sync with existing map” or “Update from new CSV” feature could:

- Match rows by LinkedIn URL (or another key) to the existing map.
- Only enrich profiles that are new (not yet in the map).
- Optionally mark or remove profiles that are in the map but not in the new CSV (departed).
- Reuse existing enriched data for unchanged profiles so you don’t re-scrape them.

That would require new API and UI (e.g. “Update from CSV” against an existing map slug and merge/diff logic). It’s not implemented yet.

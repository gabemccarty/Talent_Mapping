# Packaging and Running on GitHub Pages (and elsewhere)

## The short version

- **GitHub Pages serves only static files** (HTML, JS, CSS, images). It does **not** run your Go server.
- This app is a **Go backend + embedded static frontend**. Maps, save, list, and enrichment all hit `/api/*` endpoints that only exist when the Go server is running.
- So you have two realistic options:

| Option | What you get |
|--------|----------------|
| **A. Deploy the full app** | Run the Go binary (with a database) on a host that supports Go. The server serves both the API and the static UI. **No GitHub Pages.** |
| **B. Static on GitHub Pages + API elsewhere** | Put the static files on GitHub Pages and run the Go API on another host. Requires a small frontend change so the UI calls your API URL instead of relative `/api/`. |

---

## 1. Package the app (for any deployment)

From the repo root:

```bash
# Build the binary (static files are embedded at build time)
make build
# or
go build -o talent-mapping .
```

You get a single binary `talent-mapping`. To run it:

- Set `PORT` if you want something other than 3000.
- Set `DATABASE_URL` (or MySQL vars) if you want map persistence. Without a DB, the app still runs but maps won’t persist.

```bash
export PORT=8080
export DATABASE_URL="postgres://user:pass@host:5432/dbname"
./talent-mapping
```

So “packaging” = build the binary + (optionally) zip it with a README or run script. No need to copy the `static/` folder separately; it’s embedded.

---

## 2. Run the full app (no GitHub Pages)

Deploy the **single binary** to any host that runs Linux binaries and gives you a URL:

- **Internal apps platform** (from your README):  
  `apps-platform auth login` then `apps-platform app deploy`
- **Railway / Render / Fly.io / etc.**  
  Use a Dockerfile or a build step that runs `go build -o talent-mapping .` and then runs `./talent-mapping`. Set `PORT` and `DATABASE_URL` in the host’s env.

The app serves:

- `GET /` → `static/index.html`
- `GET /api/*` → your API
- Other static assets from the embedded `static/` fs

So “run on the internet” = run this binary (and a DB) somewhere; you don’t need GitHub Pages for that.

---

## 3. Use GitHub Pages for the UI only (optional)

If you specifically want the **Talent Map UI** to be served from GitHub Pages (e.g. `https://<user>.github.io/talent-mapping/`), you can do that, but the **API must run somewhere else** (same options as above).

### 3.1 Publish the static site to GitHub Pages

1. Copy (or build) the static files that the app normally serves. Those are under `static/` in the repo:
   - `static/index.html`
   - `static/favicon.svg`
   - `static/js/` (e.g. `parser.js`, etc.)

2. Either:
   - Put them in a branch named `gh-pages` (or in the branch you use for GitHub Pages), e.g. in a folder like `talent-mapping/`, **or**
   - Use the same repo’s **Settings → Pages** and set “Source” to that branch (and folder if applicable).

3. Your site will be available at something like:
   - `https://<username>.github.io/<repo>/`  
   or  
   - `https://<username>.github.io/<repo>/talent-mapping/`  
   depending on how you laid out the branch.

By default, the current frontend uses **relative** URLs (`fetch('/api/...')`). On GitHub Pages, `/api/...` does not exist, so every API call would 404.

### 3.2 Point the UI to your API (required for GH Pages)

You need the UI to call your **deployed Go backend** (e.g. `https://your-app.fly.dev`) instead of the same origin.

1. **Deploy the Go app** (the same binary) to a host and note the public URL, e.g. `https://talent-map-api.fly.dev`.

2. **Add a configurable API base in the frontend** so that when the page is opened from GitHub Pages it uses that URL:
   - For example, in `static/index.html`, at the top of the first `<script>` block, set a global:
     ```js
     var API_BASE = window.API_BASE || '';  // '' = same origin; or set via data attribute / query / build
     ```
   - Then replace every `fetch('/api/...')` with `fetch(API_BASE + '/api/...')` (and any other place that builds API URLs).
   - When you publish to GitHub Pages, either:
     - Inject `window.API_BASE = 'https://talent-map-api.fly.dev'` via a small inline script before your main bundle, or
     - Build a “GH Pages” variant of `index.html` that sets `API_BASE` to your API URL.

3. **CORS**: Your Go app already sends `Access-Control-Allow-Origin: *`, so the browser will allow requests from `https://<user>.github.io` to `https://your-app.fly.dev`.

After that, “run on GitHub Pages” means: open the GitHub Pages URL; the UI is served from GitHub, and the UI talks to your API on the other host.

---

## 4. One-command “publish to GitHub Pages” (static only)

If you just want to push the current static files to a `gh-pages` branch so GitHub serves them (and you’ll add API base later):

```bash
# From repo root
git subtree push --prefix static origin gh-pages
# or, if you want the site at repo root of gh-pages:
mkdir -p /tmp/talent-map-pages && cp -r static/* /tmp/talent-map-pages && cd /tmp/talent-map-pages && git init && git add -A && git commit -m "Static site for GH Pages" && git push -f <your-repo-url> main:gh-pages
```

Or use GitHub Actions to copy `static/` into the Pages branch on every push to `main`. That’s “package and run on GitHub Pages” in the sense of “build and publish the static part”; the **running** part (API) still needs a separate host.

---

## Summary

| Goal | What to do |
|------|------------|
| **Package** | `make build` (or `go build -o talent-mapping .`). One binary. |
| **Run the app** | Run that binary (and DB) on a server or PaaS. Not GitHub Pages. |
| **Use GitHub Pages** | Publish `static/` to a `gh-pages` branch (or Actions). Then add `API_BASE` (or equivalent) in the frontend and run the Go API on another host. |

If you tell me which host you prefer (e.g. Fly.io, Render, internal platform), I can outline exact steps for that host next.

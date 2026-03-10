# How to put this on GitHub and publish on GitHub Pages (for dummies)

No code changes. Just follow these steps in order.

---

## Part 1: Upload the project to GitHub

### 1. Create a new repo on GitHub

1. Go to [github.com](https://github.com) and sign in.
2. Click the **+** (plus) at the top right → **New repository**.
3. **Repository name:** pick a name (e.g. `talent-mapping-product`).
4. Leave **Public** selected.
5. **Do not** check “Add a README” or “Add .gitignore” (you already have code).
6. Click **Create repository**.

### 2. Push your local folder to that repo

Open Terminal (or Command Prompt) and go into your project folder, then run the commands below. **Replace `YOUR_USERNAME` and `YOUR_REPO_NAME`** with your GitHub username and the repo name you just created.

If this folder **is not** a git repo yet:

```bash
cd /path/to/talent-mapping-product
git init
git add .
git commit -m "Initial commit"
git branch -M main
git remote add origin https://github.com/YOUR_USERNAME/YOUR_REPO_NAME.git
git push -u origin main
```

If this folder **is already** a git repo (you already ran `git init` before):

```bash
cd /path/to/talent-mapping-product
git add .
git commit -m "Initial commit"
git branch -M main
git remote add origin https://github.com/YOUR_USERNAME/YOUR_REPO_NAME.git
git push -u origin main
```

If it asks for a password, use a **Personal Access Token** (GitHub → Settings → Developer settings → Personal access tokens) instead of your normal password.

Done. Your code is on GitHub.

---

## Part 2: Publish on GitHub Pages

### 3. Turn on GitHub Pages

1. On GitHub, open **your repo** (the one you just pushed to).
2. Click **Settings** (top menu of the repo).
3. In the left sidebar, click **Pages** (under “Code and automation” or “Build and deployment”).
4. Under **Build and deployment**:
   - **Source:** choose **GitHub Actions** (not “Deploy from a branch”).
5. Don’t change anything else. The page may say “Your site is ready to be published” until the first workflow runs—that’s normal.

### 4. Let the workflow run

- Every time you **push to the `main` branch**, a workflow runs and publishes the `static/` folder to GitHub Pages.
- If you just pushed in Part 1, the workflow may already be running.
- Go to the **Actions** tab of your repo. You should see a run for “GitHub Pages” or “Deploy to GitHub Pages”. Wait until it has a **green check**.

### 5. Open your site

When the workflow is green:

- Your site is at: **https://YOUR_USERNAME.github.io/YOUR_REPO_NAME/**
- Example: if your username is `jane` and the repo is `talent-mapping-product`, the URL is:  
  **https://jane.github.io/talent-mapping-product/**

Open that URL in your browser. You should see the Talent Map app (the static UI).  
*Reminder: the UI will only work fully if the Go backend and database are running somewhere else; GitHub Pages only serves the static files.*

---

## Quick reference

| Step | What to do |
|------|------------|
| 1 | GitHub → New repository → create (no README) |
| 2 | Terminal: `git init`, `add`, `commit`, `remote add origin`, `push` |
| 3 | Repo → **Settings** → **Pages** → Source: **GitHub Actions** |
| 4 | Repo → **Actions** → wait for green check |
| 5 | Open **https://YOUR_USERNAME.github.io/YOUR_REPO_NAME/** |

To update the site later: change code, then `git add .`, `git commit -m "Update"`, `git push`. The workflow will run again and update the site.

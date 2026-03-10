# GCP Secret Manager: DB password for Talent Map

The app needs a Postgres password to connect when using Cloud SQL. Store it in Secret Manager and expose it as `DB_PASSWORD` to the Cloud Run service.

---

## Step 1: Get the actual password value

Use the password for the Cloud SQL user your app uses (e.g. the one matching `DB_USER` like `talent-mapping-sa@experimental-apps-v2.iam`, or a dedicated DB user you created with a password). If you don’t have one yet, create a DB user with a password in Cloud SQL, or use the one your DBA/platform team gave you.

---

## Step 2: Create the secret in GCP

### Option A: Google Cloud Console

1. Open **Secret Manager**:  
   https://console.cloud.google.com/security/secret-manager  
   (or search “Secret Manager” in the top bar).

2. Select the **same project** your app runs in (e.g. `experimental-apps-v2`).

3. Click **+ CREATE SECRET**.

4. Fill in:
   - **Name**: `talent-mapping-db-password`  
     (With `enable_secrets = true`, apps-platform often expects secrets named `{app-name}-{secret-suffix}`; the app reads the **env var** `DB_PASSWORD`, so the platform may map this secret to `DB_PASSWORD` if it supports that.)
   - **Secret value**: paste the DB password (no quotes).
   - **Region**: same as your Cloud Run service if required, or default.

5. Click **CREATE**.

### Option B: gcloud CLI

```bash
# Replace PROJECT_ID and the actual password
export PROJECT_ID=experimental-apps-v2
echo -n "YOUR_DB_PASSWORD_HERE" | gcloud secrets create talent-mapping-db-password \
  --project="$PROJECT_ID" \
  --data-file=-
```

To create a new version for an existing secret:

```bash
echo -n "YOUR_DB_PASSWORD_HERE" | gcloud secrets versions add talent-mapping-db-password \
  --project="$PROJECT_ID" \
  --data-file=-
```

---

## Step 3: Let the Cloud Run service read the secret

The service account that runs your Cloud Run service (e.g. `talent-mapping-sa@PROJECT_ID.iam.gserviceaccount.com`) needs **Secret Manager Secret Accessor** on this secret.

### Console

1. In Secret Manager, open the secret **talent-mapping-db-password**.
2. Go to **PERMISSIONS** (or the “Manage permissions” / info panel).
3. **Add principal**:  
   - Principal: `talent-mapping-sa@experimental-apps-v2.iam.gserviceaccount.com`  
   - Role: **Secret Manager Secret Accessor**  
   (Use your project’s actual service account if different.)
4. Save.

### gcloud

```bash
export PROJECT_ID=experimental-apps-v2
gcloud secrets add-iam-policy-binding talent-mapping-db-password \
  --project="$PROJECT_ID" \
  --member="serviceAccount:talent-mapping-sa@${PROJECT_ID}.iam.gserviceaccount.com" \
  --role="roles/secretmanager.secretAccessor"
```

---

## Step 4: Expose the secret as DB_PASSWORD to Cloud Run

The app reads **the environment variable** `DB_PASSWORD`. You have to map the secret to that env var.

### If your apps-platform does it for you

- Some platforms map secrets to env vars by name (e.g. secret `talent-mapping-db-password` → env `DB_PASSWORD`).  
- If you have an **apps-platform** or internal docs that say “secrets are injected as env vars”, follow that (often “add secret X” is enough after Step 2–3).  
- If there’s an **apps-platform** command like `app secret set db-password <value>`, that may create the secret and wire it; use that and then redeploy.

### If you configure Cloud Run yourself (Google Cloud Console)

1. Open **Cloud Run**:  
   https://console.cloud.google.com/run  
2. Select your project and open the **talent-mapping** service.
3. Click **EDIT & REVISE NEW REVISION**.
4. Open **Variables & Secrets** (or **Container, Variables & Secrets**).
5. Under **Secrets**:
   - Click **Reference a secret**.
   - Choose **talent-mapping-db-password** and pick the latest version.
   - Set **Reference method** to **Exposed as environment variable**.
   - **Name**: `DB_PASSWORD`.
6. Deploy the new revision.

### If you use gcloud to deploy/update the service

You’d add something like (syntax can vary by how you deploy):

```bash
--set-secrets="DB_PASSWORD=talent-mapping-db-password:latest"
```

(Exact flag depends on your deploy process; check `gcloud run deploy --help` for `--set-secrets`.)

---

## Step 5: Redeploy and test

1. Redeploy the app (e.g. `make deploy` or `apps-platform app deploy`) so the new revision with `DB_PASSWORD` is live.
2. In the app, use **Save & get shareable link** (or trigger a save).  
   If it still fails, check:
   - Secret name and project match what Cloud Run uses.
   - Service account has Secret Accessor on the secret.
   - Env var name is exactly `DB_PASSWORD` (no typo).
   - Password is correct for the `DB_USER` and instance.

---

## Summary

| Step | What to do |
|------|------------|
| 1 | Have the Cloud SQL user’s password. |
| 2 | Create secret `talent-mapping-db-password` in Secret Manager (Console or gcloud). |
| 3 | Grant **Secret Manager Secret Accessor** to the Cloud Run service account on that secret. |
| 4 | Map the secret to env var **DB_PASSWORD** (via apps-platform or Cloud Run Console/gcloud). |
| 5 | Redeploy and test save/share. |

The app already supports `DB_PASSWORD` (and `PGPASSWORD`) in the Cloud SQL fallback; it does not read Secret Manager directly for the DB password. Getting the value into the `DB_PASSWORD` environment variable is what matters.

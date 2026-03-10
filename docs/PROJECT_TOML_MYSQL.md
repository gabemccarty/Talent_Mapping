# project.toml: MySQL not working

If `enable_mysql = true` in `project.toml` doesn't seem to do anything, try the following.

## 1. Use the exact key and type

Keys are **lowercase**, value is boolean **`true`** (not a string):

```toml
name = "my-app"
enable_mysql = true
```

Wrong: `enable_my_sql = true`, `enable_mysql = "true"`, `mysql = true`.

## 2. Redeploy after changing project.toml

The apps platform reads `project.toml` at **deploy time**. Edit the file, then:

```bash
apps-platform app deploy
```

Changes to `project.toml` do not apply until you deploy.

## 3. Only one database type per app

The platform may only provision **one** database per app. If you have both:

```toml
enable_postgres = true
enable_mysql = true
```

set the one you don't use to `false`:

```toml
enable_postgres = false
enable_mysql = true
```

## 4. Minimal project.toml for MySQL

```toml
name = "my-app"
enable_postgres = false
enable_mysql = true
enable_secrets = true

[metadata]
owner = "you@company.com"
description = "My app"
```

## 5. Check env vars after deploy

Once deployed, the service gets:

- `MYSQL_INSTANCE_CONNECTION_NAME`
- `MYSQL_DB_USER` (e.g. `my-app-sa`, no `@project.iam`)
- `MYSQL_DB_NAME` (e.g. `my_app`)

If these are not set in the running container, the platform did not enable MySQL for this app. Check platform docs or Slack (#eng-apps-platform-v2) for the current `project.toml` schema and any extra steps (e.g. approval, feature flag).

## 6. This app (talent-mapping) uses Postgres

The talent-mapping backend is implemented for **Postgres** only (`internal/store/store.go`). To use MySQL you would need to add a MySQL driver and connection logic using `MYSQL_*` env vars. For now, keep `enable_postgres = true` for this app.

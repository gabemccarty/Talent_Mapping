# How to edit project.toml

**Do not paste the contents of project.toml into the terminal.** The shell will try to run each line as a command and you'll get "command not found".

## Option 1: Open in your editor

```bash
# From repo root (talent-mapping-product)
cursor project.toml
# or
code project.toml
# or
open -e project.toml
```

Then change the values in the file (e.g. set `enable_mysql = true`, `enable_postgres = false`), save, and run `apps-platform app deploy`.

## Option 2: Use sed (terminal)

```bash
# From repo root
sed -i '' 's/enable_postgres = true/enable_postgres = false/' project.toml
sed -i '' 's/enable_mysql = false/enable_mysql = true/' project.toml
```

(Only if your project.toml already has an `enable_mysql` line.)

## Option 3: Cat and redirect (replace whole file)

```bash
cd /path/to/talent-mapping-product
cat > project.toml << 'EOF'
name = "my-app"
enable_postgres = false
enable_mysql = true
enable_secrets = true

[metadata]
owner = "you@company.com"
description = "My app"
EOF
```

Replace the values (name, owner, description) as needed. Then deploy: `apps-platform app deploy`.

---

**This app (talent-mapping)** uses Postgres in code. Its `project.toml` should keep `enable_postgres = true`. Use MySQL only if you're in a different app that has MySQL support.

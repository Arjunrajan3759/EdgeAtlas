# Local development

See [prerequisites](PREREQUISITES.md). On this Windows machine enter Ubuntu with `wsl -d Ubuntu-24.04 -u root` from the repository. A newly installed distribution has no regular developer account yet. On Linux use a Docker-enabled user. From the repository root run

```bash
bash scripts/edge doctor
bash scripts/edge init
bash scripts/edge up
bash scripts/edge status
bash scripts/edge integration
bash scripts/edge stop
```

Open http://127.0.0.1:8088/ before stopping. Check /rpc/live and /rpc/ready for HTTP 200. Init generates a random local password once in ignored .env. Keep that file paired with the persistent database. To run a separate environment in a second checkout use `export COMPOSE_PROJECT_NAME=edgealternate HTTP_PORT=18088` before init and keep those variables for stop. Use unique project names to avoid sharing volumes. No source edits. Build stages resolve dependencies on first use. The default installation uses compiled static files. See [commands](COMMANDS.md) and [troubleshooting](TROUBLESHOOTING.md).

For a configuration-only rehearsal use `PUBLIC_DOMAIN=edge.invalid docker compose -f compose.yaml -f infra/deployment/production.yaml config -q` after init. The overlay expects a bare DNS name, Caddy TLS and persistent certificate state. Do not launch the overlay until operator approval and production review.

Keep the Ubuntu terminal open during development. WSL stopped automatically when the final shell exited during testing. Reopen Ubuntu and run the up task again if needed.

## Phase 4 preview on Windows

From PowerShell in the repository with Docker running, use the commands below. Keep the terminal open. The normal stack has no sample data on a new database. Apply migrations before using the lookup. The separate p4 command creates a random local project with five synthetic fixtures and tests the real detail view, then stops that project while preserving volumes. It never seeds your regular database.

```powershell
wsl -d Ubuntu-24.04 -u root -- bash scripts/edge init
wsl -d Ubuntu-24.04 -u root -- bash scripts/edge up
wsl -d Ubuntu-24.04 -u root -- bash scripts/edge migrate
Start-Process http://127.0.0.1:8088/
wsl -d Ubuntu-24.04 -u root -- bash scripts/edge integration
wsl -d Ubuntu-24.04 -u root -- bash scripts/edge p4
wsl -d Ubuntu-24.04 -u root -- bash scripts/edge stop
```

Use your configured HTTP_PORT if different. To keep WSL running during interactive work, leave a second Ubuntu shell open. From Ubuntu, run `P4_CAPTURE=/tmp/edgeatlas-captures bash scripts/edge p4` to save rendered home pages outside Git.

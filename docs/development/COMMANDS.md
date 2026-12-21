# Bash interface

Bash ships with the target Linux environments. Run bash scripts/edge followed by one task. No global Node, Go or task manager needed.

|Task|Effect|
|---|---|
|doctor, init|Report tool versions and daemon availability, then generate missing local configuration and validate|
|install|Build frozen dependency stages in Docker cache|
|up, status, logs, stop|Build and wait, list, tail, remove project containers and network while keeping volumes|
|build, cross|Compose images locally, or build both platforms into BuildKit cache|
|format|Write gofmt and Prettier changes via mounted sources|
|backend, frontend|Run Go formatting check, vet and tests or Svelte check, ESLint, Prettier and Vitest|
|lint, test|Run both check groups|
|integration|Check live local stack through Caddy and worker probe|
|ci|Init, install, tests, cross, up and smoke. Stop separately|
|generate, migrate|Exit 2 until reviewed inputs exist|

Use bash scripts/tools for pinned CLI checks. P2 will use sqlc generate with sqlc.yaml and goose -dir database/migrations on an identified disposable target. P3 will use buf lint and buf generate with buf.gen.yaml, Go plugins from the plugins stage and ES plugin from web dependencies. Connect Web uses generated service descriptors. No P1 domain generation.

Optional Vite development from apps/web requires the pinned Node and pnpm, pnpm install --frozen-lockfile and API_TARGET set to the API origin reachable from Vite. Use the internal Compose network for api:8080. The production browser uses relative /rpc only. Playwright reads BASE_URL and requires its browser installed in a test environment.

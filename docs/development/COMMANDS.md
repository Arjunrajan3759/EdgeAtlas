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
|generate|Generate sqlc bindings from migrations and named queries|
|migrate|Apply pending Goose migrations to the current local Compose database|
|p2|Run [isolated storage verification](DATABASE.md) with PostgreSQL and Go|
|contracts|Lint, compare against the retained descriptor and check generation twice|
|rpc-generate|Refresh generated bindings after compatible schema changes|
|p3|Run [RPC verification](../api/P3.md) including contracts, P2 storage and both proxy routes|
|p4|Run the isolated [browser gate](../design/P4.md) with seeded PostgreSQL, Caddy, Chromium and Firefox. Set P4_CAPTURE to an output directory for screenshots.|
|p5|Run the [HTTPS identity gate](../api/P5.md) with synthetic accounts, a local mailbox and disposable PostgreSQL and Redis.|
|p6|Run the [catalogue gate](../api/P6.md) with 32 source-backed editions followed by isolated synthetic test cases.|
|p7|Run [discovery and comparison](../api/P7.md) on disposable releases with Chromium and Firefox.|
|p8|Run [recommendation verification](../api/P8.md) against three isolated releases. P8_LOAD=1 adds the local ranking measurement.|

Use bash scripts/tools for pinned CLI checks. P2 uses sqlc generate with sqlc.yaml and goose -dir database/migrations on an identified disposable target. P3 uses buf lint and buf generate with buf.gen.yaml, Go plugins from the plugins stage and ES plugin from web dependencies. Connect Web uses generated service descriptors. P5 adds IdentityService over HTTPS.

Optional Vite development from apps/web requires the pinned Node and pnpm, pnpm install --frozen-lockfile and API_TARGET set to the API origin reachable from Vite. Use the internal Compose network for api:8080. The production browser uses relative /rpc only. Playwright reads BASE_URL and requires its browser installed in a test environment.

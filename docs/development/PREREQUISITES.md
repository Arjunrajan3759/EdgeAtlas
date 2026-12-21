# Build environment

Run Bash inside Linux or WSL2. Use a Linux checkout for fast file access. Docker access is privileged. Use a trusted user, Git, OpenSSL, curl and Docker Engine with Compose v2.24.4+ and a multi-platform BuildKit builder. Keep both Linux platforms enabled. A containerd image store is the tested configuration. No native language tools required.

|Tool|Observed state on 21 Dec 2026|
|---|---|
|Windows Git 2.55.0, WSL 2.7.10|AVAILABLE|
|Windows Go 1.27.4 and Node 26.14.0|OPTIONAL|
|Windows Docker CLI, pnpm, Buf, sqlc, Goose, PostgreSQL and Redis CLI|MISSING, use WSL|
|Ubuntu 24.04 WSL2, Linux Git 2.43|AVAILABLE after registering distribution|
|Docker Engine 29.10.2, Compose 5.8.1, Buildx 0.39.1|AVAILABLE after installing Docker CE from Docker Ubuntu repository|
|Go 1.27.5, Node 24.24.0, pnpm 10.34.10, Caddy 2.11.9|CONTAINER PROVIDED|
|PostgreSQL 17 with psql, Redis 7.4 with redis-cli|CONTAINER PROVIDED|
|Buf 1.76.0, sqlc 1.31.1, Goose 3.30.2|CONTAINER PROVIDED|
|protoc|OPTIONAL, Buf compiles schemas|
|protoc-gen-go 1.36.12, protoc-gen-connect-go 1.21.1, protoc-gen-es 2.17.0|CONTAINER PROVIDED by build targets|
|adapter-static 4.0.1|INCOMPATIBLE with Kit 2, replaced with 3.0.11|

Use apps/web/package.json and pnpm-lock.yaml for exact JS versions, apps/server/go.mod and go.sum for Go. Connect 1.21.1, Protovalidate 1.4.1 and Asynq 0.26.0 reserved for later phases. Keep indirect pins until imports land. No claim of wire compatibility until P3. No invented schema. Redis 7.4 has RSALv2/SSPLv1 license choices, review distribution obligations before handoff. Go BSD, PostgreSQL permissive, Caddy and ECharts Apache 2.0, Svelte MIT. Retain notices and repeat advisory and license review at P10.

## Compatibility references

[Docker Ubuntu](https://docs.docker.com/engine/install/ubuntu/) and [cross builds](https://docs.docker.com/build/building/multi-platform/) guide native build stages. [Go releases](https://go.dev/doc/devel/release) guide patch selection. [Static adapter](https://svelte.dev/docs/kit/adapter-static), [Vite](https://vite.dev/guide/) and [pnpm](https://pnpm.io/installation) inform Node and peer choices. [Buf](https://buf.build/docs/generate/), [Connect Go](https://connectrpc.com/docs/go/getting-started/), [Connect Web](https://connectrpc.com/docs/web/getting-started/), [sqlc](https://docs.sqlc.dev/en/latest/guides/using-go-and-pgx.html) and [Goose](https://github.com/pressly/goose) govern generation and migrations.

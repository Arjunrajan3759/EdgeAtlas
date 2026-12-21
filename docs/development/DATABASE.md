# P2 storage and recovery

From Windows PowerShell in the checkout, enter WSL with `wsl.exe -d Ubuntu-24.04 -u root`. Run these commands in that Ubuntu terminal. Keep it open while using the site.

```bash
bash scripts/edge doctor
bash scripts/edge init
bash scripts/edge up
bash scripts/edge migrate
bash scripts/edge status
bash scripts/edge integration
bash scripts/edge p2
bash scripts/edge stop
```

Before stopping, open http://127.0.0.1:8088/ in Windows. In another PowerShell window, run `curl.exe -i http://127.0.0.1:8088/rpc/ready`. A healthy stack returns HTTP 200 with an empty body. The startup page is still the only UI. P2 runs separately and does not populate development tables.

## Operations

Goose applies forward-only migrations to the current local Compose project's edge database. Check the project and volume identity before migration. Use the generated URL-safe local password. API_POOL_LIMIT and WORKER_POOL_LIMIT are separate, 1-64, default 4 each. Budget combined connections below server capacity. Connect and read deadlines are three seconds and writes five seconds. scripts/edge generate regenerates sqlc pgx/v5 bindings. The P2 suite compares generated output from an independent directory and fails on drift.

For recovery stop writes, retain volumes and the failed release, take a consistent pg_dump of edge and protect the copy separately. Restore the last verified database dump to a new isolated empty target with psql -X -v ON_ERROR_STOP=1. Check goose_db_version, manufacturer IDs, catalogue pointer, owner counts and outbox status before applying compatible forward migrations. Compare against the protected source and restore the corresponding application images. Keep the original until verification. No automatic down migration or production restore.

## Schema crosswalk

|Requirements|Migration and invariants|
|---|---|
|D1, M02|00001 maker, family, variant and partial unique vendor edition key. 00002 revision, release and listing keys prevent mixed parents.|
|D2, D4, D5|00002 class, host requirement, dependency, interface and software. Compatibility decisions remain downstream.|
|D3, D10|00002 component, memory, storage and physical values with explicit units, signed temperatures and nullable capacities.|
|D6, D7|00002 profile, measurement and benchmark. Composite references tie measurements to their profile.|
|D8, D9|00002 exact decimal offers, fact states, sources, evidence and derived inputs. Typed child triggers reject mismatches.|
|M06, M07|00001 account and token. 00003 owner-scoped collections, released selections, audit and receipts.|
|N3, N6|00003 job, outbox and asset. Conditional current release update, retained history, atomic writes and isolated recovery drill.|

The primary key supports variant lookup. Revision class supports selective filters. Owner and timestamp order supports history. Evidence, profile and market indexes target provenance and price checks. Small fixture scans are expected. Revisit selectivity with P6 data. Database access remains internal. A service must authenticate the principal before passing an owner ID. Publishing assumes upstream reviewed input. Future P6 review must enforce evidence completeness and prevent changing published facts. Snapshot display JSON holds replay values. Full workspace features belong to P9.

## Fixture manifest

database/fixtures/p2.sql is synthetic and uses a fixed 2026-12-01 00:00 UTC clock. Labels derive stable UUIDs for two owners, one maker, one family, five variants covering all classes and two operating modes (15 TOPS at 10 W, 40 at 25 W). Two INR sellers straddle the 30-day cutoff by one second. Two sources dispute one memory fact. The Go integration test creates the second revision and races two release updates, saves an earlier comparison and archives its listing. The P2 runner creates fresh empty, upgrade and restore databases on a private internal Docker network with transient trust authentication and tmpfs storage. No host database port. No real seed users or hardware.

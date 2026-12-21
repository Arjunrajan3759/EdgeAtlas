# EdgeAtlas · Application architecture

**Design target · v1.0** — One repository, one Go application with API and worker entry points, one static browser client and one deployment host. See [SPECS.MD](SPECS.MD) for requirements and [README.MD](README.MD) for the delivery sequence.

## 1. Production topology

```mermaid
flowchart TD
    B[Browser] -->|HTTPS| C[Caddy]
    C -->|Static assets| S[SvelteKit build]
    C -->|ConnectRPC| A[Go API]
    A --> P[(PostgreSQL)]
    A --> R[(Redis)]
    A --> V[Private file volume]
    R --> W[Go worker]
    W --> P
    W --> V
    W --> E[Email provider]
    P --> K[Encrypted backup]
    V --> K
    K --> O[Off-machine storage]
```

**Five long-running containers.** Caddy serves the bundled static SvelteKit build and reverse proxies RPC requests. The API, worker, PostgreSQL and Redis complete the set. Build tooling, migrations and backup jobs are one-off tasks. Node is a build dependency. Keep RPC, health and asset routes ahead of the browser fallback. Unknown RPC paths must return RPC errors, never the home page.

- Use the same origin for pages and RPC. In development Vite proxies the same relative RPC path. Keep hostnames, published ports, database connections, TLS settings, timeouts and storage paths configurable.
- In production expose web ingress on 80/443. Restrict operator access separately. Databases, worker, diagnostics and internal administrative tooling remain private. Caddy owns TLS and trusted proxy headers.
- Local development supports Windows 11 via WSL2 and Linux. Production targets Ubuntu ARM64 on one Oracle A1 Flex VM. Plan for 2 OCPUs, 6 GB RAM and 50 GB boot storage initially, subject to current free limits and capacity. No fixed public address, domain or cloud account is required for development.

## 2. Repository boundaries

| Proposed path | Ownership and dependency rule |
|---|---|
| apps/web/ | Svelte 5, TypeScript, static SvelteKit, pnpm, Vite, Tailwind CSS, Bits UI, Lucide and ECharts. Only public runtime settings reach the browser. |
| apps/server/cmd/api/ and apps/server/cmd/worker/ | Two entry points from one Go module. Construct dependencies, handle lifecycle and stop gracefully. |
| apps/server/internal/ | Domain modules, use cases, adapters, authorization and background handlers. Core scoring takes immutable inputs and has no network or SQL calls. |
| proto/ | Versioned Protocol Buffers, Buf settings, validation rules and generation targets. Shared contract for Connect-Go and Connect-Web. |
| database/migrations/ and database/queries/ | Ordered Goose migrations and named, parameterized sqlc queries. pgx v5 with pgxpool. |
| database/seeds/ | Separate synthetic fixture sets and evidence-backed catalogue imports. Never bootstrap production with test users. |
| infra/ | Docker build definitions, Compose, Caddy, backups and deployment templates. Root entry points should be documented in the implementation README. |
| docs/ and docs/evidence/ | Design decisions, operator runbooks and compact sanitized gate reports. Large logs and captures stay outside Git. |
| PHASES/ and TESTS/ | Paired implementation briefs and acceptance plans. Keep these independent of executable test source. |

### Dependency direction

```mermaid
flowchart LR
    UI[Svelte UI] --> G[Generated clients]
    G --> T[Connect handlers]
    T --> U[Go use cases]
    U --> D[Domain rules]
    U --> I[Storage interfaces]
    I --> Q[SQL and Redis adapters]
```

Transport handlers validate requests, resolve a principal, call use cases and map errors. Services enforce ownership, workflow and transaction scope. SQL adapters implement storage interfaces. Generated database rows stay behind those adapters. Use explicit conversions between domain values, SQL data and protobuf messages.

## 3. RPC map and contracts

These are proposed service responsibilities. Freeze field numbers and the exact request/response dictionary in P0.3. Add a versioned package, stable IDs, UTC timestamps, currency codes, exact price representation, typed units, presence for optional facts and an unspecified enum value. Never reuse retired numbers or names.

| Service | Operations | Boundary |
|---|---|---|
| Health | Live, Ready | Minimal public status. Detailed dependency checks stay private. |
| Identity | Register, Verify, SignIn, SignOut, CurrentUser, RequestReset, CompleteReset, UpdateSettings | Throttled, generic recovery responses, anti-CSRF on mutations. |
| Catalogue | ListManufacturers, ListVariants, GetVariant, ListFacets | Published only. Return total, stable paging and revision. |
| Comparison | Compare, RequestExport | Validate 2–4 distinct published IDs or authorized snapshots. |
| Recommendation | Evaluate, Explain | Validate constraints, eligibility, weights, reasons and version. Prefer explanations inside Evaluate to avoid result drift. |
| Workspace | List, Save, Rename, Delete, Bookmark, Rerun | Verified owner, server-derived account. Use desired final state for bookmarks. |
| Administration | Draft, PreviewImport, ConfirmImport, Review, Publish, Archive, SetAccountStatus, Audit | Role checks and optimistic revision preconditions. |
| Jobs | GetStatus, RequestDownload | Match user or guest owner. Stream private file bytes through an authorized same-origin route. |

**Request handling.** Use Go net/http and Chi around Connect handlers. Apply request IDs, size limits, deadlines, recovery, structured logs, origin/CSRF checks, principal lookup, role and object checks, Protovalidate and domain checks as applicable. Return safe errors for invalid input, missing identity, denial, not found, conflicts, limits and unavailable dependencies. Avoid revealing private object existence. Return a correlation ID. Never expose SQL, stack traces, connection details or tokens. Retry reads conservatively. Retry writes only with server-enforced idempotency.

## 4. Catalogue and persistence

```mermaid
erDiagram
    MANUFACTURER ||--o{ FAMILY : produces
    FAMILY ||--o{ VARIANT : groups
    VARIANT ||--o{ REVISION : retains
    REVISION ||--o{ PROFILE : defines
    PROFILE ||--o{ MEASUREMENT : supports
    REVISION ||--o{ OFFER : lists
    REVISION ||--o{ DEPENDENCY : requires
    REVISION ||--o{ FACT : describes
    FACT ||--o{ EVIDENCE : cites
    SOURCE ||--o{ EVIDENCE : supports
```

The diagram shows identity and provenance. A fact is a logical item of evidence, not a mandate to put all searchable values in one generic key/value table. Typed relations carry the following data.

| Record group | Identity, cardinality and invariants |
|---|---|
| Manufacturer, family, variant | Stable UUIDs. Unique manufacturer slug, family within manufacturer and variant key within family. Check part number and hardware revision in vendor scope when supplied. Keep searchable aliases. |
| Revision and catalogue release | Unique version per variant. A published release maps every visible variant to an immutable revision. Atomically advance the current release on publication. Keep prior snapshots. |
| Components, memory, interfaces, storage, physical details | Revision-owned child records with typed integers, decimals, units and controlled vocabularies. Quantities cannot be negative. Preserve supplied units. |
| Dependencies and support | Link required, included and supported items to another variant or named external item. Reject accidental self-dependencies. Record connector, interface, versions, compatibility state and documented alternatives. |
| Profiles, measurement and benchmark | One profile belongs to exactly one revision. Scope, statistic, unit, precision, sparsity and method identify a measurement. Include workload details for benchmarks. No combining measurements from unrelated profiles. |
| Offers | Variant revision, seller, market, observation time, amount, currency, bundle, availability and terms. Index lookup by variant, market, currency and time. Keep offer history. |
| Sources, evidence, review and audit | Immutable source snapshot metadata with typed fact links. Every published claim must resolve to a fact and source. Enforce link integrity with real references. Store reviewer, time and change reason. |
| Users, tokens and roles | Unique normalized account identity, password hash, active status, auth version and role. Expiring single-use recovery and verification token digests. No plaintext credentials in durable business records. |
| Bookmarks, projects, comparisons and runs | Unique user/variant bookmark and project/variant membership. Tenant-scoped reads. Ordered distinct comparison items. Persist immutable display snapshots with catalogue release, profile IDs and scoring version. |
| Jobs, outbox, assets | Unique operation key scoped to owner and action. Job owner is exactly one guest or user. Persist status, attempts, opaque object key, expiry and outcome. Asset files live outside the public root. |

Prefer ordinary PostgreSQL types and foreign keys for searchable facts. Use JSONB sparingly for import payloads, immutable display snapshots or rule inputs. Put units in names or explicit columns. Avoid floating-point money. Use composite indexes for actual sort/filter patterns and owner lookups. Review query plans before adding indexes. Limit both API and worker pool sizes so the combined maximum leaves space for migrations and maintenance.

**Write boundaries.** One commit for publication plus audit, project changes plus ownership checks, each accepted async request plus outbox, and recovery-token consumption plus credential update. Ensure concurrent edits use expected versions. Keep external network calls outside SQL transactions. Migrations must be reviewable and safe to run once in deployment. For destructive changes use an expand/migrate/contract sequence and verified backup.

## 5. Request journeys

### Search and recommendation

```mermaid
sequenceDiagram
    participant U as Browser
    participant A as Go API
    participant P as PostgreSQL
    U->>A: Constraints, preferences and page
    A->>A: Validate and select comparison basis
    A->>P: Read one catalogue release
    P-->>A: Candidate profiles, offers and sources
    A->>A: Classify, normalize, rank and explain
    A-->>U: Results, reasons, revision and scoring version
```

Use SQL to narrow candidates without silently discarding the unverified set. Return counts and exclusions consistently. Score across all eligible profiles before pagination. Inject the evaluation clock. Use the fixed examples and R1–R6 in [SPECS.MD](SPECS.MD).

### Optimistic state

Svelte runes own transient fields, dialogs and sliders. TanStack Svelte Query owns fetched data. Key queries by normalized arguments, page, version and user context where needed. Deduplicate in-flight reads. Suggested fresh periods are 60 minutes for lookups, 15 for detail, 5 for search, comparison, recommendations and profile, 1 for bookmarks. Stale data can refresh quietly. Never use a cached permission decision as server authorization.

For a bookmark, cancel conflicting fetches, snapshot affected entries, update immediately, serialize or version writes per item, then reconcile with the server. Roll back only the failed mutation if still current. Refetch on uncertain timeout. Clear user-specific caches and pending callbacks at identity changes. Never optimistically grant roles, complete authentication or publish hardware.

### Background work

```mermaid
sequenceDiagram
    participant U as Browser
    participant A as API
    participant P as PostgreSQL
    participant R as Redis
    participant W as Worker
    U->>A: Request comparison PDF
    A->>P: Commit snapshot, job and outbox
    A-->>U: Return job ID
    W->>P: Claim pending dispatch
    W->>R: Enqueue Asynq task
    R-->>W: Deliver job ID
    W->>P: Claim job and load snapshot
    W->>W: Render and store private PDF
    W->>P: Mark ready with expiry
    U->>A: Poll status and request file
    A->>P: Verify ownership and expiry
    A-->>U: Stream authorized file
```

The worker process also runs a small outbox dispatcher and recovery sweep. Keep queue payloads minimal. Reconcile stale leases and queued jobs after Redis loss. Use an operation key and atomic claim so retries produce one logical output. Persist status as queued, running, succeeded, failed or expired. Use bounded exponential backoff, five processing attempts by default and a visible terminal reason. A slow provider must not delay the request thread.

PDF and image writes use temporary files and atomic promotion. Delete temporary exports after 24 hours and reject access at expiry even before cleanup. Email sends need a provider idempotency key when supported. A mail provider can accept a message before the worker records success. Record ambiguous outcomes, reconcile or flag for review, and never promise exactly-once email. Protect any short-lived outbound token material separately from its verification digest, keep it out of Redis, logs and audit records, and erase it after delivery or expiry.

## 6. Trust boundaries and operating defaults

| Area | Intended behavior |
|---|---|
| Sessions | Random opaque identifier, server-side Redis state with TTL. Use a host-only HttpOnly, Secure, SameSite=Lax cookie on HTTPS. Default 30-minute idle limit and 24-hour absolute limit. Rotate on sign-in and privilege changes. Delete on logout. Cross-check active status and credential version before protected work. Fail closed on session-store loss. |
| Browser writes | Same-origin by default. Validate origin and session-bound anti-CSRF token on state changes, including pre-auth flows via a guest session. Keep credentials out of browser persistent storage. Escape imported text and deploy a restrictive content security policy. |
| Credentials | Argon2id with unique salts. Start no lower than 19 MiB, 2 iterations and parallelism 1, then calibrate concurrency against the target. Expire reset links at 15 minutes and verification links at 24 hours. Throttle by source and account, avoid identity disclosures. |
| Abuse controls | Initial isolated-test limits of 5 failed sign-ins per 15 minutes per account, 30 per source and 5 guest exports per 10 minutes per guest plus 30 per source in that window. Provide recovery and retry guidance. Only trust forwarded addresses from the configured proxy. |
| Uploads | Administrator only. Images limited to JPEG, PNG or WebP, 5 MiB, 20 megapixels. Check actual content and decoded bounds, re-encode in worker and assign server-generated names. Import CSV limited to 2 MiB and 500 rows. Store originals privately. |
| Downloads | Validate owner and lifetime on each request. Return attachment headers and private cache controls. Expose no raw storage path. Public product images are sanitized derivatives only. |
| Logging | Go log/slog JSON with UTC time, request or job ID, service, method, outcome, duration and safe error class. Record slow-query timing without parameters. Never log secrets, cookies, tokens, email body, full RPC payloads or private file URLs. |
| Redis | Distinct key prefixes for sessions, rate limits and Asynq. Use queue-compatible persistence, memory headroom and noeviction. Monitor rejected writes. A prefix does not isolate memory. Recover durable work from PostgreSQL. Never restore expired authenticated sessions as business data. |

## 7. Deployment and recovery

1. Build pinned AMD64 and ARM64 images. Confirm PDF fonts, browser renderer if used, image dependencies and static assets on ARM64. Distinguish emulated checks from native runs.
2. Use CI for generation drift, lint, tests and artifact digests. A documented manual release is sufficient. Store secrets outside Git. Validate disk, ingress, DNS, TLS and port configuration before publishing.
3. Bind a free subdomain only if available and authorized. Use an approved sender such as a dedicated Gmail account through its API under applicable limits. Test with a local mail sink first. No live mail without permission.
4. Back up PostgreSQL and unique assets to encrypted off-machine storage within confirmed free capacity. Keep one independent recoverable copy. Start with seven daily sets if capacity allows. Alert before expiry or capacity exhaustion. Keep recovery keys separate.
5. On failure, drain writes and jobs, record the release, restore a compatible image and schema, validate catalogue counts and sample file hashes, invalidate sessions and reconcile pending jobs. Test destructive recovery on an isolated copy. Do not automatically reverse a data-changing migration.
6. If free compute is unavailable, preserve a tested local demo and mark P11 blocked. The hosting operator decides on alternatives. Do not buy capacity or generate artificial traffic.

## Reference checks for implementation

Recheck applicable documentation when selecting versions or deploying. These links describe the dependencies. Project-specific limits above are proposed engineering decisions.

- [Connect for Go](https://connectrpc.com/docs/go/getting-started/) · [Connect for Web](https://connectrpc.com/docs/web/getting-started/) · [sqlc and pgx](https://docs.sqlc.dev/en/latest/guides/using-go-and-pgx.html)
- [Svelte Query](https://tanstack.com/query/latest/docs/framework/svelte/overview) · [Asynq](https://github.com/hibiken/asynq) · [Redis eviction](https://redis.io/docs/latest/reference/eviction/)
- [OWASP passwords](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html) · [sessions](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html) · [CSRF](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html) · [uploads](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html)
- [Oracle Always Free](https://docs.oracle.com/en-us/iaas/Content/FreeTier/freetier_topic-Always_Free_Resources.htm) · [Caddy HTTPS](https://caddyserver.com/docs/automatic-https) · [Gmail API](https://developers.google.com/workspace/gmail/api/guides/sending)

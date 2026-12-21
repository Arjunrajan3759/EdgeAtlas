# EdgeAtlas · Product and engineering specifications

**v1.0 target · 21 December 2026 · Planning baseline**  
Owner of product decisions — project lead. Implementation and local verification — Codex. Production infrastructure — hosting operator. Each identifier below is a requirement, not evidence that it has passed.

## 1. What a visitor should be able to decide

An engineer needs a board under ₹40,000 with at least 8 GB of RAM. It must support a particular camera and deliver enough throughput in a power mode the robot can sustain. EdgeAtlas should show the evidence for each match, distinguish missing evidence from a failure and explain why the cheapest accelerator may still need a host. A visitor can complete this journey without signing up.

| ID | Obligation | Acceptance phase |
|---|---|---|
| M01 | Register, verify email, sign in and out, change settings, reset password and revoke sessions. | P5, P9 |
| M02 | Curate a dated, source-backed catalogue with five hardware classes. Publish at least 30 distinct variants across at least five manufacturers. Aim for 50. | P2, P6 |
| M03 | Browse manufacturers, product pages and searchable, filterable, paginated results. Keep URL state on reload and back navigation. | P7 |
| M04 | Compare 2–4 distinct variants, highlight differences, chart compatible values, view sources and request a PDF. | P7, P9 |
| M05 | Evaluate strict constraints, classify uncertain cases, rank eligible profiles and explain each decision. | P8 |
| M06 | Save bookmarks, project shortlists, comparisons, preferences and recommendation runs privately. Reopen historical results or explicitly rerun. | P9 |
| M07 | Manage catalogue data, verification, imports, publication, archival, revisions and account status with an audit trail. | P5, P6, P9 |

**V1 exclusions.** No shopping cart, purchasing, automatic host bundle design, scraped prices, live exchange rates, vendor portals, community submissions, chatbot, learned ranking or native mobile app. The ConnectRPC surface serves the EdgeAtlas client. No public developer platform is promised.

## 2. Roles, screens and observable behavior

| Actor | Allowed | Boundaries |
|---|---|---|
| Visitor | Home, manufacturer directory, explore, details, compare, recommendations, PDF request and own temporary downloads | No persistent workspace. Use a scoped guest session for jobs. |
| Verified member | All public actions, own settings, saved runs, named projects, items and bookmarks | No access to other members' objects, even with a valid object ID. |
| Administrator | Member features for own account, catalogue review, publish, archive, import, manage account status and view audit entries | No implicit access to private user collections. Protect the last active administrator. |

- **UX1 · Navigation.** Home offers Explore and Find a board. Persistent comparison selection shows count and can be cleared. Detail pages expose product dependencies, offers, operating modes, compatible software and references. Use an onyx and white light/dark design, clear units and visible focus. Provide loading, empty, offline/error, retry, pending and completed states. Never rely on color alone.
- **UX2 · Search.** Match vendor, family, model, part number and aliases without case sensitivity. AND across filter groups, OR within a selected category or maker group. Required interfaces and software are all required. Filter on hardware class, budget, memory, performance, power and compatibility. Sort by name, price or compatible performance. Use stable variant ID as final tie-breaker. Unknown values sort last. Default page size 20, maximum 100.
- **UX3 · Comparison.** Permit mixed product classes with a visible dependency warning. Show original values and modes. Hide misleading winner badges, derived ratios and incompatible chart series. A table must carry the same information as each chart. A fifth selection offers replacement rather than silently dropping a board.
- **UX4 · Replay.** A bookmark points to the current product. A saved comparison or run captures displayed values, selected modes, reasons, source references, catalogue revision, scoring version, timestamp and input choices. A new run creates a new result. Archival preserves prior snapshots.
- **UX5 · Ownership.** Public discovery survives sign-out. Remove private client state on account changes. Server response is authoritative. A failed save restores the prior state without undoing a later successful change.

## 3. Hardware facts

| ID | Required representation |
|---|---|
| D1 · Identity | Manufacturer → family → variant → operating profile. Variant is the orderable edition. Retail offers and operating profiles never increase the variant count. Use stable IDs and optional vendor part numbers. Track hardware revision, aliases, lifecycle and publication separately. |
| D2 · Class | Single-board computer, developer kit, system on module, add-on accelerator or complete edge system. Describe supplied components, required carrier, host, storage, cooling and power. Explicitly record whether a host is needed. |
| D3 · Components | Processor kind, architecture, model, count, cores and frequency. Separate memory pools by type, capacity, bandwidth and dedicated/shared status. Keep expansion distinct from installed storage. Do not sum overlapping shared memory. |
| D4 · Interfaces | Protocol, connector, quantity, generation, lanes, direction and applicable mode. Record explicit supported or incompatible hosts. Physical fit alone cannot prove functional support. |
| D5 · Software | OS, version, SDK, driver, runtime, framework and supported precision. Native, conversion required, unsupported and unknown are distinct. Conversion requires a documented path and does not satisfy a native-only request. |
| D6 · Power and performance | Record profile, firmware, scope, precision, sparsity, unit, measurement basis and evidence. Keep minimum, typical, measured peak, enforced cap and supply rating distinct. Keep advertised peaks separate from measured throughput. |
| D7 · Benchmarks | Source, profile, model/version, input shape, precision, runtime, batch size, methodology, measured metric, units and conditions. Do not rank unlike tests as a common workload. |
| D8 · Offers | Seller, country, currency, exact amount, stock status, observation time, URL, included parts, taxes and shipping status. India and INR are defaults. No currency conversion. Disclose excluded costs. Never claim full system cost from a module price. |
| D9 · Evidence | Source URL, title, section or page where applicable, retrieved date, reviewer, original value and unit, normalized value and link to the actual fact. Preserve conflicting claims and derived input references. |
| D10 · Physical | Dimensions, weight, cooling method, supply voltage, ambient temperature range and storage interfaces when available. Unknown stays unknown. |

### Publication and data quality

1. A draft can be incomplete. Review then publish a complete revision atomically. Require manufacturer, family, variant identity, category, host requirement, lifecycle status, at least one documented AI capability, dated evidence and reviewer. One administrator may review their own edit. Log who changed what, when and why.
2. Keep known zero, unknown, disputed and not applicable distinct. A missing value cannot become zero. Preserve GB versus GiB and normalize to bytes for comparisons. Keep exact money and decimal measurements. Unit conversions require explicit factors.
3. Use manufacturer documents for hardware facts, dated retailer listings for prices and identified reports for measurements. Record retrieval dates in UTC. Count only actual published verified products toward the launch minimum. Exclude mock records and duplicates. Archived products remain recoverable for history. Discontinued items are excluded from new recommendations by default.
4. Import flow is preview, validation, duplicate report, explicit confirmation, transactional publication. Invalid rows block the batch. Preserve the last published revision on failure. Never auto-fetch arbitrary imported links.
5. Mark offers older than 30 × 24 hours stale. The exact boundary is fresh. Future-dated records are invalid. Choose the lowest verified, in-stock, fresh offer for the selected variant or specified bundle in the requested market and currency. Break ties by most recent observation then ID. Display product price and unknown extras. If no qualifying evidence exists, a price requirement is unverified. A verified offer above the limit fails the listed-price test.

## 4. Recommendation contract · scoring version 1

**R1 · Eligibility before scoring.** Apply inclusive minimum and maximum limits. Evaluate variant-wide conditions once and all mode-sensitive constraints on the same profile. A profile fails if any requirement is known false. Otherwise missing or disputed required evidence makes it unverified. All true means confirmed. A variant is confirmed if any profile passes, unverified if none passes and at least one is unverified, otherwise excluded. Treat a variant with no mode evidence as an unknown mode when a mode-sensitive requirement is requested. Show reasons in all three groups.

**R2 · Compatibility.** A standalone request excludes an add-on that requires a host. If the user supplies a host, verify connector, electrical interface and support evidence. Explicit incompatibility fails. Absent proof is unverified. A strict power cap needs matching proof of an upper bound at the requested scope. Typical draw, TDP or a supply rating alone cannot prove it.

**R3 · Metrics.** Fix the comparison basis before scoring. Match precision, sparsity, workload, measurement type, unit and scope. Divide throughput by watts only from aligned measurements in the same profile and scope, with a positive denominator. Advertised TOPS do not substitute for measured FPS. A profile with an unknown or zero denominator has no efficiency metric.

| Preference | Default weight | Input |
|---|---:|---|
| Performance | 30 | Comparable throughput, higher is better |
| Energy efficiency | 25 | Compatible throughput per watt, higher is better |
| Affordability | 20 | Comparable fresh price, lower is better |
| Memory | 15 | Usable capacity of selected pool, higher is better |
| Software fit | 10 | Average of requested optional software matches. Native = 1, allowed conversion = 0.5, known unsupported = 0. Unknown stays missing. |

**R4 · Common basis.** Validate each weight as a finite value from 0 to 100. Reject all-zero input and empty ranges such as minimum price above maximum. Weights need not total 100. Use the same active criteria across the full confirmed profile set before pagination. Drop an unavailable, incompatible or constant criterion for the entire set, and explain it. Never reward missing evidence by changing weights for only one board. If no positive differentiating criterion remains, return unranked matches in stable name and ID order.

**R5 · Calculation.** For each active benefit use (value − minimum) / (maximum − minimum). Reverse the result for cost. Divide each active weight by the sum of active weights. Multiply the weighted sum by 100. Choose the highest scoring eligible profile per variant. Resolve equal profile scores by stable profile ID. Order descending by unrounded score then stable variant ID. Display one decimal. Explain that the score is relative to this candidate set. A change to the query, data or rule version may change rankings.

**R6 · Explanation.** Return matched constraints, selected profile, evidence links, excluded criteria, score contributions, one meaningful advantage and a trade-off where data supports them. Never invent a reason. With no matches, show the limiting constraints and let the user opt to adjust them.

### Fixed example for implementation and testing

All data below is synthetic. Three confirmed products use the same measurement protocol and have fresh INR offers. Only speed and affordability are weighted, at 60 and 40.

| Variant | FPS | INR | Speed points | Cost points | Total |
|---|---:|---:|---:|---:|---:|
| A | 30 | 20,000 | 0 | 40 | 40 |
| B | 50 | 30,000 | 40 | 20 | 60 |
| C | 60 | 40,000 | 60 | 0 | 60 |

B precedes C on ID. A budget of ₹30,000 excludes C before normalization. B then scores 60 and A scores 40. Never normalize on just the visible page.

## 5. Operating requirements

These are design targets and proposed v1 defaults. Keep deployment-specific values configurable. Validate each in the phase named by the test plans.

| ID | Acceptance target |
|---|---|
| N1 · Performance | Warm server p95 below 500 ms separately for search and ranking at ten concurrent clients. Test for 60 seconds after a 15-second warm-up, at least 200 successful requests per operation, no unexpected errors. Record host, dataset, percentiles and resource usage. |
| N2 · Interaction | Light/dark, keyboard operation, labelled controls and focus, responsive at 360, 768 and 1440 CSS pixels. Only contained comparison regions may scroll horizontally. Check Chromium and Firefox. |
| N3 · Reliability | Persist confirmed business writes in PostgreSQL. Queue work durably, tolerate duplicate delivery and expose failures. Cache loss cannot destroy account data. No synchronous PDF rendering, image transformation or email delivery in request handlers. |
| N4 · Portability | Clean-clone Docker Compose on Linux AMD64 including WSL2 and Linux ARM64 on the target host. Environment-based configuration, relative project paths, pinned dependencies, reproducible artifacts and no credentials in Git. |
| N5 · Privacy | Server authorization and ownership checks on every private operation and download. Session cookies, CSRF controls, safe logging, file limits, failure handling and revocation per ARCH.MD. |
| N6 · Recovery | Encrypted off-machine backups of PostgreSQL and irreplaceable files every 24 hours. Target ≤24 hours data loss and ≤2 hours restore time once a replacement host is available. Prove recovery in isolation. Keep a recoverable copy outside the VM account. |
| N7 · Cost | Oracle Cloud Always Free target ₹0/month. Verify eligibility, capacity, storage, outbound traffic, DNS and sender assumptions with the operator. No paid upgrades without explicit permission. No availability guarantee. |
| N8 · Verification | Test all applicable gates on the candidate revision. Zero known cross-user disclosures, lost confirmed writes, broken mandatory journeys or open critical/high release defects. Never count skipped or simulated production checks as production success. |

## 6. Decision boundaries

The 12-phase plan retains all seven modules from P0.1. Scoring normalization, cache times, limits, session timeouts, recovery targets and test sizes are explicit proposed defaults for reproducibility. A change needs a dated rationale, affected requirement IDs and updated tests. Confirm academic permission for the Go/PostgreSQL change separately from engineering readiness. No hosting allocation or faculty approval is assumed.

## 7. Acceptance trace

Start with these gates when a requirement changes. Rerun downstream journeys that depend on the altered behavior. The phase plans give detailed parameters.

| Requirements | Primary test references | What must be observed |
|---|---|---|
| M01, N5 | [P5](TESTS/TESTS-5.MD) T01–T06, [P9](TESTS/TESTS-9.MD) T05 | Account lifecycle, revocation, cross-account isolation and delivery |
| M02, D1–D10 | [P2](TESTS/TESTS-2.MD) T02–T04, [P6](TESTS/TESTS-6.MD) T01–T05 | Variant identity, unit precision, publication, evidence and offers |
| M03, UX1–UX2 | [P4](TESTS/TESTS-4.MD) T01–T05, [P7](TESTS/TESTS-7.MD) T01–T02 and T06 | Accessible navigation, deterministic search, stable pages and fresh results |
| M04, UX3 | [P7](TESTS/TESTS-7.MD) T03–T05, [P9](TESTS/TESTS-9.MD) T04 | Defensible metrics and a private, readable export |
| M05, R1–R6 | [P8](TESTS/TESTS-8.MD) T01–T07 | Truth tables, ranking arithmetic, common criteria and explanations |
| M06, UX4–UX5 | [P9](TESTS/TESTS-9.MD) T01–T02 | Historical replay and optimistic state reconciliation |
| M07 | [P6](TESTS/TESTS-6.MD) T02–T06, [P9](TESTS/TESTS-9.MD) T07 | Publishing, account state, audited changes and safe files |
| N1, N2 | [P10](TESTS/TESTS-10.MD) T03–T04, [P11](TESTS/TESTS-11.MD) T05 | Response time, accessible journeys and native runtime health |
| N3, N6 | [P9](TESTS/TESTS-9.MD) T03–T06, [P10](TESTS/TESTS-10.MD) T06, [P11](TESTS/TESTS-11.MD) T06 | Deferred operations, durable state and recovery |
| N4, N8 | [P1](TESTS/TESTS-1.MD) T01–T05, [P3](TESTS/TESTS-3.MD) T01–T06, [P10](TESTS/TESTS-10.MD) T01–T07 | Reproducibility, contract integrity, test evidence and release quality |
| N7 | [P0](TESTS/TESTS-0.MD) T06, [P11](TESTS/TESTS-11.MD) T01 and T07 | Free-tier assumptions confirmed separately from actual hosting |

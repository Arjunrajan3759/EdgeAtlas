# Design review · 2026-12-21

## P0.4 worksheet

Use exact fractions until display, injected UTC, one release. For each profile false dominates missing, missing dominates true. Across profiles confirmed outranks uncertain then excluded. 15 TOPS at 10 W fails speed, 40 at 25 W fails cap for >=30 and <=15. Both fail so exclude. At 30 and 15 enforced pass both. Typical 15 instead leaves cap unknown.

Normalize over confirmed profiles before pagination. Drop missing, incomparable and constant columns globally. Sum 100 × active weight fraction × (x-min)/(max-min), complement for cost. No useful weight means name then ID without score. Choose best profile then sort variants descending, break ties by respective ascending IDs. For SPECS A/B/C, speed range 30–60 gives 60 × (0,20/30,1) = 0,40,60. Price range INR 20000–40000 gives 40 × (1,1/2,0) = 40,20,0. Totals 40,60,60 yield B,C,A. Cap 30000 removes C. Ranges now 20 FPS and INR 10000. B earns 60+0 and A 0+40.

Manufacturer walkthrough reviewed 2026-12-21, design only.

- [Pi specifications](https://www.raspberrypi.com/products/ai-hat/) map AI HAT+ to one family, Hailo-8L 13 and Hailo-8 26 TOPS editions, Pi 5 host. Only latter clears comparable 20 TOPS.
- [Hailo interfaces](https://hailo.ai/products/ai-accelerators/hailo-8-m2-ai-acceleration-module/) map M.2 to add-on, check PCIe lanes and key separately. Standalone fails, unnamed host support unknown.
- [NVIDIA FAQ](https://developer.nvidia.com/embedded/faq) maps Orin Nano developer kit to one variant with standard and Super profiles conditional on JetPack and configuration. Software alone leaves hardware identity unchanged. No verified INR prices or measured efficiency assumed for any example.

## P0.5 routes

```mermaid
flowchart TD
 Home --> Manufacturers --> Explore
 Home --> Explore --> Details --> Compare --> Export --> Status --> Download
 Home --> Find --> Results --> Save
 Compare --> Save
 Save --> Login --> Verify --> ReturnToSelection --> Workspace
 Save --> Workspace --> Replay --> Rerun
 Workspace --> Settings
 Admin --> Draft --> Review --> Publish
 Admin --> Accounts
 Admin --> Audit
```

Static routes use lowercase node names, stable IDs and public filters in URL. Local runes own tray, dialogs and mobile drawers, Query owns server results. Preserve selection on same-origin sign-in return, reconfirm save. Mobile stacks controls with focus return and scrolls comparison table only. Empty explore clears filters by choice, no matches explains limits. Pending export polls, failure offers retry with same key, expiry requires new request. Offline retain public stale data with retry. Denial clears private state. Stale draft reloads diff. Keyboard and chart tables in both themes.

## P0.6 trust and walkthroughs

Use ARCH §§1,5–7 topology and defaults. Browser HTTPS → Caddy → private API. Public catalogue only. Guest CSRF export validates release, snapshots 2–4 selections and atomically writes owner job and outbox. Worker dispatches via Redis, claims lease, renders privately. API verifies guest digest at poll and stream, denies at 24 h. Admin publication validates role, review, expected revision and evidence then commits release mapping, pointer and audit together or rolls back. Redis failure denies protected calls, SQL failure fails readiness, worker retries five times. Restrict accounts, uploads, audit and logs to authorized principals. Operator holds DB credentials, sender token, TLS state, mail encryption key and separate recovery key outside Git. Encrypted independent daily backups, isolated restore within two hours after host availability.

## P0.7 responsibility and trace

Codex owns engineering and verification through P10, operator P11, project lead scope and academic decision. IDs below denote mandatory tests inclusive.

|Requirements|Phase and checks|
|---|---|
|M01 UX5|P5 T01–06, P9 T05|
|M02 D1–10 all five D2 classes|P2 T01–06, P6 T01–05|
|M03 UX1–2 visitor|P4 T01–05, P7 T01–02,06|
|M04 UX3|P7 T03–05, P9 T04|
|M05 R1–6|P8 T01–07|
|M06 UX4–5 member|P9 T01–02, P2 T05|
|M07 admin|P5 T04, P6 T02–06, P9 T07|
|N1 N2|P10 T03–04, P11 T05|
|N3 N6|P9 T03–06, P10 T06, P11 T04,06|
|N4 N8|P1 T01–05, P3 T01–06, P10 T01–07|
|N5|P5 T01–06, P10 T05|
|N7|P0 T06, P11 T01,07|

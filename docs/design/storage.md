# P0.2 · PostgreSQL dictionary

Each line is one relation. Implicit id UUID PK generated server-side. @table means UUID FK to id, ? nullable, ! unique, parentheses composite unique. Plain fields are required text unless typed. All dates are timestamptz UTC, counts integer >=0, quantities numeric(30,10) >=0, money numeric(20,4) >=0, flags boolean. Reject blanks and nonfinite values. Every FK restricts deletion. Archive, revoke or expire instead. Index referencing columns for joins and integrity checks. Children inherit owner and visibility.

```mermaid
erDiagram
 manufacturer ||--o{ family : groups
 family ||--o{ variant : identifies
 variant ||--o{ revision : versions
 release ||--o{ listing : freezes
 revision ||--o{ listing : published
 revision ||--o{ fact : owns
 fact ||--o{ evidence : substantiates
 source ||--o{ evidence : documents
 revision ||--o{ profile : supports
 profile ||--o{ measurement : scopes
 account ||--o{ snapshot : saves
 account ||--o{ project : owns
 project ||--o{ member_item : contains
 job ||--|| outbox : dispatches
 job ||--o{ asset : produces
```

Catalogue service owns administrator-reviewed manufacturer facts, retailer offers and identified benchmark reports. Stable keys survive renames. Enforce same manufacturer for part identity and same revision for child links with composite references. Each typed observation uses a distinct fact with matching kind. Split independently disputed fields into separate observations with field path. Unknown payload fields stay null. Require typed value for known including zero. Evidence retains every alternative. Publish only under SPECS §3 checks.

```
manufacturer slug! name
family @manufacturer slug name (manufacturer,slug)
variant @family key @manufacturer part? hardware_rev? (family,key) (manufacturer,part,hardware_rev including null revision when part present)
revision @variant version:int model aliases:text[] class:D2 host_required:flag? lifecycle:active|discontinued|unknown state:draft|reviewed|published|archived reviewer:@account? reviewed:date? (variant,version)
release published:date @account
listing @release @variant @revision (release,variant)
current_release singleton:flag! true @release
profile @revision mode firmware? (revision,mode)
fact @revision profile:@profile? path kind:typed child name state:known|unknown|disputed|na unit? normalized:quantity? conversion_factor:quantity?
source url title retrieved:date publisher
evidence @fact @source section? original unit? reviewer:@account
derivation result:@fact input:@fact (result,input) acyclic
component @fact! kind architecture? model? count:int? cores:int? hz:quantity?
memory @fact! pool type? bytes:bigint? bandwidth_Bps:quantity? sharing:shared|dedicated|unknown
storage @fact! interface installed:flag bytes:bigint?
physical @fact! property:length|width|height|mass|cooling|voltage|min_temp|max_temp value:numeric? label? unit:mm|g|V|C|method
interface @fact! protocol connector? count:int? generation? lanes:int? direction:in|out|both|unknown
dependency @fact! target:@variant? external? relation:included|required|supported|incompatible version? interface:@interface? alternative_group?
software @fact! kind:os|sdk|driver|runtime|framework name version? precision? support:native|conversion|unsupported|unknown conversion_path?
measurement @fact! @profile scope:chip|board|system statistic:min|typical|peak|cap|supply|throughput basis:advertised|measured|enforced precision? sparsity? value:quantity? unit:W|TOPS|FPS|ms method?
benchmark @measurement! model version shape precision runtime batch:int methodology conditions
offer @fact! seller country:char(2) currency:char(3) amount:money stock:in|out|unknown observed:date url bundle included:text[] tax:included|extra|unknown shipping:included|extra|unknown
```

Exactly one dependency target, never self. Nonnegative bytes, positive batch and conversion factor. ISO market and currency. GIN aliases and lower-case search vector for lookup, B-tree listing(release,variant) for stable paging, fact(revision,path), measurement(profile,unit,scope), offer(country,currency,observed desc) for eligibility. Check plans in P2.

Identity owns registration and token records. Workspace owns authenticated input. Worker owns generated file and delivery state. API creates intent and audit from validated requests. Never derive owner from payload.

```
account normalized_email! password_hash verified:flag active:flag role:member|admin auth_version:int preferences:jsonb
token @account purpose:verify|reset digest:bytea! expires:date used:date?
bookmark @account @variant (account,variant)
project @account name version:int (account,name)
member_item @project @variant (project,variant)
snapshot @account @release kind:comparison|run name created:date scoring_version:int? inputs:jsonb display:jsonb archived:flag
selection @snapshot @revision profile:@profile? position:int (snapshot,position) (snapshot,revision)
job account:@account? guest_digest:bytea? action:pdf|mail|image|import operation_key request_digest:bytea payload:jsonb status:queued|running|succeeded|failed|expired attempts:int lease_until:date? expires:date? outcome?
outbox @job! next_try:date dispatched:date? sealed_mail:bytea?
asset @job object_key! mime bytes:bigint digest:bytea expires:date? public:flag
audit actor:@account action target_type target_id:uuid occurred:date reason changes:jsonb
receipt @account method key request_digest:bytea result_id:uuid (account,method,key)
```

Index snapshot(account,created desc), audit(target_type,target_id,occurred), pending outbox(next_try), job(status,lease_until), expiry for sweeps. XOR job owner, unique per owner/action/key with nulls equal. Delete sealed mail on delivery/expiry. Snapshot JSON freezes UX4 plus evidence IDs, selection must match release and profiles. Validate JSON against versioned RPC shape. Restrict comparison to positions 1–4 and at least two on commit. Redact audit changes. Preferences allow theme and scoring defaults only.

Redis uses server-generated opaque suffixes. Identity owns session:{digest} including guest CSRF, account version and creation, sliding TTL min(30 min, remaining 24 h). Delete on revoke. Ingress owns limit:{action}:{subject digest}:{window}, expire at window end (login 15 min, export 10 min). Worker owns Asynq queues and leases, retain pending until ack, no result retention, sweep expired leases every minute from SQL. No eviction. Redis loss requires fresh login.

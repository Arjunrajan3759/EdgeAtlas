# P0.3 · edgeatlas.v1

Chi routes /rpc to generated Connect handlers. Each row defines a separate request and response message. Number fields from 1 in listed order on each side. Reserve removed names and numbers. IDs, keys and text are strings, version/page/size/count uint32, dates Timestamp, exact quantities and amounts decimal strings with explicit unit or currency. Nested records use storage dictionary order with id first, optional presence for nullable facts, unspecified enum zero, repeated collections. Public Product joins listing, revision, manufacturer, family and typed facts with evidence, offers and profiles. Strip internal fields including reviewer identity. SafeUser contains id, role, verified and preferences. Page is page and size (1-based, default 20, cap 100), List adds total and release. Filter follows UX2, constraints follow R1–3, weights in R3 order. Result includes release, evaluated time, version, three groups and R6 details.

G includes guest, U signed in active, M verified, A verified admin. + writes require session CSRF and origin including guest. Read retry once on unavailable. +k appends operation key, replay same digest via receipt or job, conflict on mismatch. Other writes never auto-retry, refetch state. Every denial leaves data unchanged. Service checks actor and owner inside transaction. Invalid input returns invalid_argument, expired identity unauthenticated, role permission_denied, missing or foreign object not_found, stale version aborted, limit resource_exhausted, dependency unavailable. Return request ID only with safe details.

```
Health
G Live () -> live:bool
G Ready () -> ready:bool
Identity
G CurrentUser () -> user:SafeUser?,csrf
G + Register email,password -> accepted:bool
G + Verify token -> verified:bool
G + SignIn email,password -> SafeUser,csrf
U + SignOut () -> cleared:bool
G + RequestReset email -> accepted:bool
G + CompleteReset token,password -> reset:bool
U + UpdateSettings preferences,currentPassword?,newPassword? -> SafeUser
U + RevokeSessions () -> revoked:bool
Catalogue
G ListManufacturers page -> List<manufacturer>
G ListVariants filter,sort,page,release? -> List<Product>
G GetVariant id,release? -> Product
G ListFacets filter,release? -> List<facet,count>
Comparison
G Compare selections[2..4],release? -> products[],alignedMetrics[],warnings[],release
G +k RequestExport selections[],release,snapshotId? -> jobId
Recommendation
G Evaluate constraints,weights,page -> Result
G Explain constraints,weights,release,time,version -> Result
Workspace
M List kind,page -> List<owned records>
M +k Save kind,name,inputs,release,version -> id,version
M + Rename kind,id,name,version -> version
M + Delete kind,id,version -> removed:bool
M + Bookmark variantId,desired:bool -> present:bool
M +k Rerun snapshotId -> id,Result
Administration
A +k Draft revision,version,reason -> id,version
A + PreviewImport csv -> privatePreviewId,errors[],duplicates[]
A +k ConfirmImport privatePreviewId,version,reason -> jobId
A + Review id,version,reason -> version
A + Publish id,version,reason -> release
A + Archive id,version,reason -> release
A + SetAccountStatus id,active:bool,role,version,reason -> version
A +k UploadImage id,bytes -> jobId
A Audit page -> List<audit>
Jobs
G GetStatus jobId -> status,expires?,reason?
G + RequestDownload jobId -> relativePath,expires
```

Workspace kinds project (inputs include membership), comparison, run. Verify saved inputs against server evaluation. Account version means auth_version, revision version increases on edit, released records immutable. Last active admin protected under lock. Validate CSV again at confirmation. P6 bounded synchronous import records completed intent until P9. Jobs enforce exact guest/account owner, expiry and private attachment headers again on GET. Reject unsupported selections before job commit.

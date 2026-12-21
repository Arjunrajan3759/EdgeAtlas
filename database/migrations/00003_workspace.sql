-- +goose Up
CREATE TABLE bookmark (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 owner_id uuid NOT NULL REFERENCES account,
 variant_id uuid NOT NULL REFERENCES variant,
 UNIQUE(owner_id,variant_id)
);
CREATE TABLE project (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 owner_id uuid NOT NULL REFERENCES account,
 name text NOT NULL CHECK(trim(name)<>''),
 version integer NOT NULL DEFAULT 1 CHECK(version>0),
 UNIQUE(owner_id,name)
);
CREATE TABLE member_item (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 project_id uuid NOT NULL REFERENCES project,
 variant_id uuid NOT NULL REFERENCES variant,
 UNIQUE(project_id,variant_id)
);
CREATE TABLE snapshot (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 owner_id uuid NOT NULL REFERENCES account,
 release_id uuid NOT NULL REFERENCES catalogue_release,
 kind text NOT NULL CHECK(kind IN ('comparison','run')),
 name text NOT NULL,
 created timestamptz NOT NULL DEFAULT now(),
 scoring_version integer,
 inputs jsonb NOT NULL,
 display jsonb NOT NULL,
 archived boolean NOT NULL DEFAULT false,
 CHECK(kind='comparison' OR scoring_version IS NOT NULL),
 UNIQUE(id,release_id)
);
CREATE TABLE selection (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 snapshot_id uuid NOT NULL REFERENCES snapshot,
 release_id uuid NOT NULL REFERENCES catalogue_release,
 revision_id uuid NOT NULL REFERENCES revision,
 profile_id uuid,
 position integer NOT NULL CHECK(position>0),
 FOREIGN KEY(snapshot_id,release_id) REFERENCES snapshot(id,release_id),
 FOREIGN KEY(release_id,revision_id) REFERENCES listing(release_id,revision_id),
 FOREIGN KEY(revision_id,profile_id) REFERENCES profile(revision_id,id),
 UNIQUE(snapshot_id,position),
 UNIQUE(snapshot_id,revision_id)
);
CREATE TABLE job (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 owner_id uuid REFERENCES account,
 guest_digest bytea,
 action text NOT NULL CHECK(action IN ('pdf','mail','image','import')),
 operation_key text NOT NULL,
 request_digest bytea NOT NULL,
 payload jsonb NOT NULL,
 status text NOT NULL DEFAULT 'queued' CHECK(status IN ('queued','running','succeeded','failed','expired')),
 attempts integer NOT NULL DEFAULT 0 CHECK(attempts>=0),
 lease_until timestamptz,
 expires timestamptz,
 outcome text,
 CHECK(num_nonnulls(owner_id,guest_digest)=1)
);
CREATE TABLE outbox (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 job_id uuid NOT NULL REFERENCES job UNIQUE,
 next_try timestamptz NOT NULL DEFAULT now(),
 dispatched timestamptz,
 sealed_mail bytea
);
CREATE TABLE asset (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 job_id uuid NOT NULL REFERENCES job,
 object_key text NOT NULL UNIQUE,
 mime text NOT NULL,
 bytes bigint NOT NULL CHECK(bytes>=0),
 digest bytea NOT NULL,
 expires timestamptz,
 public boolean NOT NULL DEFAULT false
);
CREATE TABLE audit (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 actor uuid NOT NULL REFERENCES account,
 action text NOT NULL,
 target_type text NOT NULL,
 target_id uuid NOT NULL,
 occurred timestamptz NOT NULL DEFAULT now(),
 reason text NOT NULL CHECK(trim(reason)<>''),
 changes jsonb NOT NULL
);
CREATE TABLE receipt (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 owner_id uuid NOT NULL REFERENCES account,
 method text NOT NULL,
 key text NOT NULL,
 request_digest bytea NOT NULL,
 result_id uuid NOT NULL,
 UNIQUE(owner_id,method,key)
);
CREATE UNIQUE INDEX user_operation ON job(owner_id,action,operation_key) WHERE owner_id IS NOT NULL;
CREATE UNIQUE INDEX guest_operation ON job(guest_digest,action,operation_key) WHERE guest_digest IS NOT NULL;
CREATE INDEX owner_history ON snapshot(owner_id,created DESC,id);
CREATE INDEX audit_history ON audit(target_type,target_id,occurred);
CREATE INDEX pending ON outbox(next_try) WHERE dispatched IS NULL;
CREATE INDEX leases ON job(status,lease_until);
CREATE INDEX expiry ON asset(expires);
CREATE INDEX token_expiry ON token(expires);

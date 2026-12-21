-- +goose Up
CREATE TABLE account (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 email text NOT NULL UNIQUE CHECK(email=lower(trim(email)) AND email<>''),
 password_hash text NOT NULL,
 verified boolean NOT NULL DEFAULT false,
 active boolean NOT NULL DEFAULT true,
 role text NOT NULL DEFAULT 'member' CHECK(role IN ('member','admin')),
 auth_version integer NOT NULL DEFAULT 1 CHECK(auth_version>0),
 preferences jsonb NOT NULL DEFAULT '{}' CHECK(jsonb_typeof(preferences)='object')
);
CREATE TABLE token (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 owner_id uuid NOT NULL REFERENCES account,
 purpose text NOT NULL CHECK(purpose IN ('verify','reset')),
 digest bytea NOT NULL UNIQUE,
 expires timestamptz NOT NULL, used_at timestamptz
);
CREATE TABLE manufacturer (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 slug text UNIQUE NOT NULL CHECK(trim(slug)<>''),
 name text NOT NULL CHECK(trim(name)<>'')
);
CREATE TABLE family (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 maker uuid NOT NULL REFERENCES manufacturer,
 slug text NOT NULL CHECK(trim(slug)<>''),
 name text NOT NULL CHECK(trim(name)<>''),
 UNIQUE(maker,slug), UNIQUE(maker,id)
);
CREATE TABLE variant (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 maker uuid NOT NULL REFERENCES manufacturer,
 family_id uuid NOT NULL,
 edition text NOT NULL CHECK(trim(edition)<>''),
 part text, hardware_rev text,
 FOREIGN KEY(maker,family_id) REFERENCES family(maker,id),
 UNIQUE(family_id,edition)
);
CREATE UNIQUE INDEX vendor_part ON variant(maker,part,hardware_rev) NULLS NOT DISTINCT WHERE part IS NOT NULL;

-- +goose Up
CREATE TABLE revision (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 variant_id uuid NOT NULL REFERENCES variant,
 version integer NOT NULL CHECK(version>0),
 model text NOT NULL CHECK(trim(model)<>''),
 aliases text[] NOT NULL DEFAULT '{}',
 class text NOT NULL CHECK(class IN ('sbc','kit','module','accelerator','system')),
 host_required boolean,
 lifecycle text NOT NULL DEFAULT 'unknown' CHECK(lifecycle IN ('active','discontinued','unknown')),
 state text NOT NULL DEFAULT 'draft' CHECK(state IN ('draft','reviewed','published','archived')),
 reviewer uuid REFERENCES account,
 reviewed timestamptz,
 CHECK(state='draft' OR (reviewer IS NOT NULL AND reviewed IS NOT NULL AND host_required IS NOT NULL)),
 UNIQUE(variant_id,version),
 UNIQUE(variant_id,id)
);
CREATE TABLE catalogue_release (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 published timestamptz NOT NULL DEFAULT now(),
 actor uuid NOT NULL REFERENCES account
);
CREATE TABLE listing (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 release_id uuid NOT NULL REFERENCES catalogue_release,
 variant_id uuid NOT NULL REFERENCES variant,
 revision_id uuid NOT NULL REFERENCES revision,
 FOREIGN KEY(variant_id,revision_id) REFERENCES revision(variant_id,id),
 UNIQUE(release_id,variant_id),
 UNIQUE(release_id,revision_id)
);
CREATE TABLE current_release (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 singleton boolean NOT NULL DEFAULT true UNIQUE CHECK(singleton),
 release_id uuid NOT NULL REFERENCES catalogue_release
);
CREATE TABLE profile (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 revision_id uuid NOT NULL REFERENCES revision,
 mode text NOT NULL,
 firmware text,
 UNIQUE(revision_id,mode),
 UNIQUE(revision_id,id)
);
CREATE TABLE fact (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 revision_id uuid NOT NULL REFERENCES revision,
 profile_id uuid,
 path text NOT NULL,
 kind text NOT NULL CHECK(kind IN ('component','memory','storage','physical','interface','dependency','software','measurement','offer','identity')),
 state text NOT NULL CHECK(state IN ('known','unknown','disputed','na')),
 unit text,
 normalized numeric(30,10) CHECK(normalized>=0),
 conversion_factor numeric(30,10) CHECK(conversion_factor>0),
 CHECK(state='known' OR normalized IS NULL),
 FOREIGN KEY(revision_id,profile_id) REFERENCES profile(revision_id,id),
 UNIQUE(revision_id,id),
 UNIQUE(id,profile_id)
);
CREATE TABLE source (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 url text NOT NULL,
 title text NOT NULL,
 retrieved timestamptz NOT NULL,
 publisher text NOT NULL
);
CREATE TABLE evidence (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 fact_id uuid NOT NULL REFERENCES fact,
 source_id uuid NOT NULL REFERENCES source,
 section text,
 original text NOT NULL,
 unit text,
 reviewer uuid NOT NULL REFERENCES account
);
CREATE TABLE derivation (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 result uuid NOT NULL REFERENCES fact,
 input uuid NOT NULL REFERENCES fact,
 UNIQUE(result,input),
 CHECK(result<>input)
);
CREATE TABLE component (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 fact_id uuid NOT NULL REFERENCES fact UNIQUE,
 revision_id uuid NOT NULL REFERENCES revision,
 FOREIGN KEY(revision_id,fact_id) REFERENCES fact(revision_id,id),
 kind text NOT NULL,
 architecture text,
 model text,
 quantity integer CHECK(quantity>=0),
 cores integer CHECK(cores>=0),
 hz numeric(30,10) CHECK(hz>=0)
);
CREATE TABLE memory (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 fact_id uuid NOT NULL REFERENCES fact UNIQUE,
 revision_id uuid NOT NULL REFERENCES revision,
 FOREIGN KEY(revision_id,fact_id) REFERENCES fact(revision_id,id),
 pool text NOT NULL,
 kind text,
 capacity_bytes bigint CHECK(capacity_bytes>=0),
 bandwidth_bps numeric(30,10) CHECK(bandwidth_bps>=0),
 sharing text NOT NULL CHECK(sharing IN ('shared','dedicated','unknown'))
);
CREATE TABLE storage (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 fact_id uuid NOT NULL REFERENCES fact UNIQUE,
 revision_id uuid NOT NULL REFERENCES revision,
 FOREIGN KEY(revision_id,fact_id) REFERENCES fact(revision_id,id),
 interface text NOT NULL,
 installed boolean NOT NULL,
 capacity_bytes bigint CHECK(capacity_bytes>=0)
);
CREATE TABLE physical (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 fact_id uuid NOT NULL REFERENCES fact UNIQUE,
 revision_id uuid NOT NULL REFERENCES revision,
 FOREIGN KEY(revision_id,fact_id) REFERENCES fact(revision_id,id),
 property text NOT NULL,
 value numeric(20,6),
 label text,
 unit text NOT NULL,
 CHECK((property IN ('length','width','height') AND unit='mm') OR (property='mass' AND unit='g') OR (property='cooling' AND unit='method') OR (property='voltage' AND unit='V') OR (property IN ('min_temp','max_temp') AND unit='C')),
 CHECK(unit='C' OR value>=0)
);
CREATE TABLE interface (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 fact_id uuid NOT NULL REFERENCES fact UNIQUE,
 revision_id uuid NOT NULL REFERENCES revision,
 FOREIGN KEY(revision_id,fact_id) REFERENCES fact(revision_id,id),
 protocol text NOT NULL,
 connector text,
 quantity integer CHECK(quantity>=0),
 generation text,
 lanes integer CHECK(lanes>=0),
 direction text CHECK(direction IN ('in','out','both','unknown')),
 UNIQUE(revision_id,id)
);
CREATE TABLE dependency (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 fact_id uuid NOT NULL REFERENCES fact UNIQUE,
 revision_id uuid NOT NULL REFERENCES revision,
 FOREIGN KEY(revision_id,fact_id) REFERENCES fact(revision_id,id),
 target uuid REFERENCES variant,
 external_name text,
 relation text NOT NULL CHECK(relation IN ('included','required','supported','incompatible')),
 version text,
 interface_id uuid,
 alternative_group text,
 FOREIGN KEY(revision_id,interface_id) REFERENCES interface(revision_id,id),
 CHECK(num_nonnulls(target,external_name)=1)
);
CREATE TABLE software (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 fact_id uuid NOT NULL REFERENCES fact UNIQUE,
 revision_id uuid NOT NULL REFERENCES revision,
 FOREIGN KEY(revision_id,fact_id) REFERENCES fact(revision_id,id),
 kind text NOT NULL CHECK(kind IN ('os','sdk','driver','runtime','framework')),
 name text NOT NULL,
 version text,
 precision_name text,
 support text NOT NULL CHECK(support IN ('native','conversion','unsupported','unknown')),
 conversion_path text,
 CHECK(support<>'conversion' OR conversion_path IS NOT NULL)
);
CREATE TABLE measurement (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 fact_id uuid NOT NULL REFERENCES fact UNIQUE,
 revision_id uuid NOT NULL REFERENCES revision,
 FOREIGN KEY(revision_id,fact_id) REFERENCES fact(revision_id,id),
 profile_id uuid NOT NULL REFERENCES profile,
 scope text NOT NULL CHECK(scope IN ('chip','board','system')),
 statistic text NOT NULL CHECK(statistic IN ('min','typical','peak','cap','supply','throughput')),
 basis text NOT NULL CHECK(basis IN ('advertised','measured','enforced')),
 precision_name text,
 sparsity text,
 value numeric(30,10) CHECK(value>=0),
 unit text NOT NULL CHECK(unit IN ('W','TOPS','FPS','ms')),
 method text,
 FOREIGN KEY(fact_id,profile_id) REFERENCES fact(id,profile_id)
);
CREATE TABLE offer (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 fact_id uuid NOT NULL REFERENCES fact UNIQUE,
 revision_id uuid NOT NULL REFERENCES revision,
 FOREIGN KEY(revision_id,fact_id) REFERENCES fact(revision_id,id),
 seller text NOT NULL,
 country text NOT NULL CHECK(country ~ '^[A-Z]{2}$'),
 currency text NOT NULL CHECK(currency ~ '^[A-Z]{3}$'),
 amount numeric(20,4) NOT NULL CHECK(amount>=0 AND amount<>'NaN'),
 stock text NOT NULL CHECK(stock IN ('in','out','unknown')),
 observed timestamptz NOT NULL,
 url text NOT NULL,
 bundle text NOT NULL,
 included text[] NOT NULL,
 tax text NOT NULL CHECK(tax IN ('included','extra','unknown')),
 shipping text NOT NULL CHECK(shipping IN ('included','extra','unknown'))
);
CREATE TABLE benchmark (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 measurement_id uuid NOT NULL REFERENCES measurement UNIQUE,
 model text NOT NULL,
 version text NOT NULL,
 shape text NOT NULL,
 precision_name text NOT NULL,
 runtime text NOT NULL,
 batch integer NOT NULL CHECK(batch>0),
 methodology text NOT NULL,
 conditions text NOT NULL
);
CREATE INDEX fact_lookup ON fact(revision_id,path);
CREATE INDEX evidence_lookup ON evidence(fact_id);
CREATE INDEX offer_market ON offer(country,currency,observed DESC);
CREATE INDEX metrics ON measurement(profile_id,unit,scope);
CREATE INDEX revision_aliases ON revision USING gin(aliases);
CREATE INDEX revision_search ON revision(lower(model),id);
CREATE INDEX revision_class ON revision(class,id);

-- Enforce typed evidence links even for bulk imports.
-- +goose StatementBegin
CREATE FUNCTION check_fact_link() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE linked fact%ROWTYPE;
BEGIN
 SELECT * INTO STRICT linked FROM fact WHERE id=NEW.fact_id;
 IF linked.kind<>TG_TABLE_NAME THEN
   RAISE EXCEPTION 'incorrect fact kind' USING ERRCODE='23514';
 END IF;
 IF TG_TABLE_NAME='memory' THEN
   IF (linked.state='known')<>(NEW.capacity_bytes IS NOT NULL) THEN
     RAISE EXCEPTION 'memory presence conflicts with evidence' USING ERRCODE='23514';
   END IF;
 ELSIF TG_TABLE_NAME='measurement' THEN
   IF (linked.state='known')<>(NEW.value IS NOT NULL) THEN
     RAISE EXCEPTION 'measurement presence conflicts with evidence' USING ERRCODE='23514';
   END IF;
 ELSIF TG_TABLE_NAME='dependency' THEN
   IF NEW.target=(SELECT variant_id FROM revision WHERE id=NEW.revision_id) THEN
     RAISE EXCEPTION 'self dependency' USING ERRCODE='23514';
   END IF;
 END IF;
 RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER typed_fact BEFORE INSERT OR UPDATE ON component FOR EACH ROW EXECUTE FUNCTION check_fact_link();
CREATE TRIGGER typed_fact BEFORE INSERT OR UPDATE ON memory FOR EACH ROW EXECUTE FUNCTION check_fact_link();
CREATE TRIGGER typed_fact BEFORE INSERT OR UPDATE ON storage FOR EACH ROW EXECUTE FUNCTION check_fact_link();
CREATE TRIGGER typed_fact BEFORE INSERT OR UPDATE ON physical FOR EACH ROW EXECUTE FUNCTION check_fact_link();
CREATE TRIGGER typed_fact BEFORE INSERT OR UPDATE ON interface FOR EACH ROW EXECUTE FUNCTION check_fact_link();
CREATE TRIGGER typed_fact BEFORE INSERT OR UPDATE ON dependency FOR EACH ROW EXECUTE FUNCTION check_fact_link();
CREATE TRIGGER typed_fact BEFORE INSERT OR UPDATE ON software FOR EACH ROW EXECUTE FUNCTION check_fact_link();
CREATE TRIGGER typed_fact BEFORE INSERT OR UPDATE ON measurement FOR EACH ROW EXECUTE FUNCTION check_fact_link();
CREATE TRIGGER typed_fact BEFORE INSERT OR UPDATE ON offer FOR EACH ROW EXECUTE FUNCTION check_fact_link();

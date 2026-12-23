-- +goose Up
-- Private, append-only import and review snapshots. Only a listing grants visibility.
CREATE TABLE editorial (
 id uuid NOT NULL,
 version integer NOT NULL CHECK(version>0),
 state text NOT NULL CHECK(state IN ('preview','draft','reviewed','published','archived')),
 actor uuid NOT NULL REFERENCES account,
 at_time timestamptz NOT NULL DEFAULT now(),
 base uuid REFERENCES catalogue_release,
 payload jsonb NOT NULL,
 original_csv text NOT NULL,
 receipt_key text,
 fingerprint bytea NOT NULL,
 job_id uuid REFERENCES job,
 PRIMARY KEY(id,version),
 UNIQUE(actor,receipt_key)
);
CREATE TABLE board_snapshot (
 revision_id uuid PRIMARY KEY REFERENCES revision,
 edit_id uuid NOT NULL,
 edit_version integer NOT NULL,
 display jsonb NOT NULL,
 FOREIGN KEY(edit_id,edit_version) REFERENCES editorial
);
CREATE INDEX editorial_actor ON editorial(actor,at_time DESC);

-- +goose StatementBegin
CREATE FUNCTION attach_claim(rev uuid, prof uuid, field_name text, claim_kind text,
 original_value text, units text, ref uuid, editor uuid, disputed boolean DEFAULT false)
 RETURNS uuid LANGUAGE plpgsql AS $$
DECLARE fid uuid;
BEGIN
 INSERT INTO fact(revision_id,profile_id,path,kind,state,unit,normalized)
 VALUES(rev,prof,field_name,claim_kind,CASE WHEN disputed THEN 'disputed' ELSE 'known' END,units,
 CASE WHEN NOT disputed AND claim_kind IN ('measurement','offer') THEN original_value::numeric END)
 RETURNING id INTO fid;
 INSERT INTO evidence(fact_id,source_id,section,original,unit,reviewer)
 VALUES(fid,ref,field_name,original_value,units,editor);
 RETURN fid;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION release_board(doc jsonb, new_release uuid, eid uuid, edit_ver integer, editor uuid, reviewed_at timestamptz)
 RETURNS uuid LANGUAGE plpgsql AS $$
DECLARE
 mid uuid; fam uuid; vid uuid; rev uuid; prof uuid; ref uuid; extra uuid; fid uuid;
 prev uuid; path_name text; old_offer offer%ROWTYPE;
 conflict boolean := coalesce(doc->>'other_value','')<>'';
BEGIN
 INSERT INTO manufacturer(slug,name) VALUES(lower(doc->>'maker'),doc->>'maker')
 ON CONFLICT(slug) DO UPDATE SET slug=excluded.slug RETURNING id INTO mid;
 INSERT INTO family(maker,slug,name) VALUES(mid,lower(doc->>'family'),doc->>'family')
 ON CONFLICT(maker,slug) DO UPDATE SET slug=excluded.slug RETURNING id INTO fam;
 SELECT id INTO vid FROM variant WHERE maker=mid AND
 (lower(edition)=lower(doc->>'model') OR (part IS NOT NULL AND lower(part)=lower(doc->>'part')));
 IF vid IS NULL THEN
  INSERT INTO variant(maker,family_id,edition,part)
  VALUES(mid,fam,doc->>'model',nullif(doc->>'part','')) RETURNING id INTO vid;
 ELSIF NOT EXISTS (SELECT FROM variant WHERE id=vid AND family_id=fam
   AND lower(edition)=lower(doc->>'model') AND lower(coalesce(part,''))=lower(coalesce(doc->>'part',''))) THEN
  RAISE EXCEPTION 'identity conflict' USING ERRCODE='23505';
 END IF;
 SELECT revision_id INTO prev FROM listing WHERE release_id=new_release AND variant_id=vid;
 INSERT INTO revision(variant_id,version,model,class,host_required,lifecycle,state,reviewer,reviewed)
 VALUES(vid,(SELECT coalesce(max(version),0)+1 FROM revision WHERE variant_id=vid),
 doc->>'model',doc->>'category',(doc->>'host')::boolean,doc->>'lifecycle','published',editor,reviewed_at)
 RETURNING id INTO rev;
 INSERT INTO board_snapshot VALUES(rev,eid,edit_ver,doc);
 INSERT INTO profile(revision_id,mode) VALUES(rev,doc->>'profile') RETURNING id INTO prof;
 INSERT INTO source(url,title,retrieved,publisher)
 VALUES(doc->>'url',concat(doc->>'title',' / ',doc->>'section'),(doc->>'retrieved')::timestamptz,doc->>'maker') RETURNING id INTO ref;
 FOREACH path_name IN ARRAY ARRAY['maker','family','model','part','category','host','lifecycle','profile','ai'] LOOP
  CONTINUE WHEN coalesce(doc->>path_name,'')='';
  extra:=ref;
  IF path_name='lifecycle' AND doc ? 'lifecycle_url' THEN
   INSERT INTO source(url,title,retrieved,publisher) VALUES(doc->>'lifecycle_url','Product lifecycle',(doc->>'lifecycle_date')::timestamptz,doc->>'maker') RETURNING id INTO extra;
  ELSIF path_name='host' AND doc ? 'compatibility_url' THEN
   INSERT INTO source(url,title,retrieved,publisher) VALUES(doc->>'compatibility_url','Host requirements',(doc->>'compatibility_date')::timestamptz,doc->>'maker') RETURNING id INTO extra;
  END IF;
  PERFORM attach_claim(rev,NULL,path_name,'identity',doc->>path_name,NULL,extra,editor);
 END LOOP;
 IF doc ? 'compatibility' THEN
  extra:=ref;
  IF doc ? 'compatibility_url' THEN
   INSERT INTO source(url,title,retrieved,publisher) VALUES(doc->>'compatibility_url','Compatibility',(doc->>'compatibility_date')::timestamptz,doc->>'maker') RETURNING id INTO extra;
  END IF;
  fid:=attach_claim(rev,NULL,'compatibility','dependency',doc->>'compatibility',NULL,extra,editor);
  INSERT INTO dependency(fact_id,revision_id,external_name,relation) VALUES(fid,rev,doc->>'compatibility','required');
 END IF;
 IF doc ? 'value' THEN
  fid:=attach_claim(rev,prof,'ai.peak','measurement',doc->>'value',doc->>'unit',ref,editor,conflict);
  IF conflict THEN
   INSERT INTO source(url,title,retrieved,publisher) VALUES(doc->>'other_url','Competing claim',(doc->>'other_date')::timestamptz,'Alternate reference') RETURNING id INTO extra;
   INSERT INTO evidence(fact_id,source_id,section,original,unit,reviewer)
    VALUES(fid,extra,'ai.peak',doc->>'other_value',doc->>'unit',editor);
  END IF;
  INSERT INTO measurement(fact_id,revision_id,profile_id,scope,statistic,basis,value,unit)
  VALUES(fid,rev,prof,doc->>'scope','peak','advertised',CASE WHEN NOT conflict THEN (doc->>'value')::numeric END,doc->>'unit');
 END IF;
 -- Carry the seller history forward with its original evidence.
 FOR old_offer IN SELECT o.* FROM offer o WHERE o.revision_id=prev AND EXISTS(SELECT FROM evidence WHERE fact_id=o.fact_id) LOOP
  INSERT INTO fact(revision_id,path,kind,state,unit,normalized)
  SELECT rev,path,kind,state,unit,normalized FROM fact WHERE id=old_offer.fact_id RETURNING id INTO fid;
  INSERT INTO evidence(fact_id,source_id,section,original,unit,reviewer)
   SELECT fid,source_id,section,original,unit,reviewer FROM evidence WHERE fact_id=old_offer.fact_id;
  old_offer.id:=gen_random_uuid(); old_offer.revision_id:=rev; old_offer.fact_id:=fid;
  INSERT INTO offer SELECT old_offer.*;
 END LOOP;
 IF doc ? 'amount' AND NOT EXISTS(SELECT FROM offer WHERE revision_id=rev AND url=doc->>'offer_url' AND observed=(doc->>'observed')::timestamptz) THEN
  INSERT INTO source(url,title,retrieved,publisher) VALUES(doc->>'offer_url','Seller listing',(doc->>'observed')::timestamptz,doc->>'seller') RETURNING id INTO extra;
  fid:=attach_claim(rev,NULL,'offer','offer',doc->>'amount',doc->>'currency',extra,editor);
  INSERT INTO offer(fact_id,revision_id,seller,country,currency,amount,stock,observed,url,bundle,included,tax,shipping)
   VALUES(fid,rev,doc->>'seller',doc->>'country',doc->>'currency',(doc->>'amount')::numeric,doc->>'stock',
   (doc->>'observed')::timestamptz,doc->>'offer_url',doc->>'bundle','{}','unknown','unknown');
 END IF;
 INSERT INTO listing(release_id,variant_id,revision_id) VALUES(new_release,vid,rev)
 ON CONFLICT(release_id,variant_id) DO UPDATE SET revision_id=excluded.revision_id;
 RETURN vid;
END $$;
-- +goose StatementEnd

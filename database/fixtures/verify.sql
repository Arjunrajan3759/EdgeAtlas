DO $$
BEGIN
 IF (SELECT count(*) FROM offer WHERE revision_id=md5('rev1')::uuid)<>2
 OR (SELECT count(*) FROM revision WHERE class IN ('kit','sbc','accelerator','system','module'))<>5
 OR (SELECT count(*) FROM offer WHERE observed >= '2026-12-01T00:00Z'::timestamptz-interval '720 hours')<>1
 THEN RAISE EXCEPTION 'fixture cardinality or clock mismatch'; END IF;
 BEGIN
   UPDATE memory SET capacity_bytes=0 WHERE capacity_bytes IS NULL;
   RAISE EXCEPTION 'unknown became zero';
 EXCEPTION WHEN check_violation THEN NULL;
 END;
 BEGIN
   INSERT INTO component(fact_id,revision_id,kind)
   VALUES(md5('fact1')::uuid,md5('rev1')::uuid,'invalid');
   RAISE EXCEPTION 'wrong fact accepted';
 EXCEPTION WHEN check_violation THEN NULL;
 END;
END $$;

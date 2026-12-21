BEGIN;
INSERT INTO account(id,email,password_hash,role)
SELECT md5('owner'||n)::uuid,'user'||n||'@example.invalid','disabled',CASE WHEN n=1 THEN 'admin' ELSE 'member' END FROM generate_series(1,2)n;
INSERT INTO family(id,maker,slug,name) VALUES(md5('family')::uuid,md5('maker')::uuid,'test','Synthetic');
INSERT INTO variant(id,maker,family_id,edition,part,hardware_rev)
SELECT md5('variant'||n)::uuid,md5('maker')::uuid,md5('family')::uuid,'Edition '||n,'P'||n,'1' FROM generate_series(1,5)n;
INSERT INTO revision(id,variant_id,version,model,class,host_required,state,reviewer,reviewed)
SELECT md5('rev'||n)::uuid,md5('variant'||n)::uuid,1,'Model '||n,
(ARRAY['sbc','kit','module','accelerator','system'])[n],n=4,'published',md5('owner1')::uuid,'2026-12-01T00:00Z' FROM generate_series(1,5)n;
INSERT INTO catalogue_release(id,actor,published) VALUES(md5('release')::uuid,md5('owner1')::uuid,'2026-12-01T00:00Z');
INSERT INTO listing(release_id,variant_id,revision_id) SELECT md5('release')::uuid,variant_id,id FROM revision;
INSERT INTO current_release(release_id) VALUES(md5('release')::uuid);
INSERT INTO profile(id,revision_id,mode) SELECT md5('mode'||n)::uuid,md5('rev1')::uuid,'mode'||n FROM generate_series(1,2)n;
INSERT INTO fact(id,revision_id,path,kind,state,normalized,unit)
SELECT md5('fact'||n)::uuid,md5('rev1')::uuid,'field'||n,
CASE WHEN n<7 THEN 'memory' ELSE 'offer' END,
CASE n WHEN 1 THEN 'unknown' WHEN 2 THEN 'disputed' WHEN 3 THEN 'na' ELSE 'known' END,
CASE n WHEN 4 THEN 0 WHEN 5 THEN 8000000000 WHEN 6 THEN 8589934592 END,
CASE WHEN n<7 THEN 'bytes' ELSE 'INR' END FROM generate_series(1,8)n;
INSERT INTO memory(fact_id,revision_id,pool,capacity_bytes,sharing)
SELECT id,revision_id,path,normalized::bigint,'unknown' FROM fact WHERE kind='memory';
INSERT INTO offer(fact_id,revision_id,seller,country,currency,amount,stock,observed,url,bundle,included,tax,shipping)
SELECT id,revision_id,path,'IN','INR',19999.9901,'in',
'2026-12-01T00:00Z'::timestamptz-interval '720 hours'-CASE path WHEN 'field7' THEN interval '0 seconds' ELSE interval '1 second' END,
'https://example.invalid','board','{}','unknown','unknown' FROM fact WHERE kind='offer';
INSERT INTO source(id,url,title,retrieved,publisher)
SELECT md5('source'||n)::uuid,'https://example.invalid/'||n,'Test','2026-12-01T00:00Z','Synthetic' FROM generate_series(1,2)n;
INSERT INTO evidence(fact_id,source_id,original,unit,reviewer)
SELECT md5('fact2')::uuid,md5('source'||n)::uuid,n::text,'GB',md5('owner1')::uuid FROM generate_series(1,2)n;
INSERT INTO fact(revision_id,profile_id,path,kind,state,normalized,unit)
SELECT revision_id,id,mode||u,'measurement','known',
CASE WHEN mode='mode1' THEN CASE u WHEN 'W' THEN 10 ELSE 15 END ELSE CASE u WHEN 'W' THEN 25 ELSE 40 END END,u
FROM profile CROSS JOIN unnest(ARRAY['TOPS','W']) u;
INSERT INTO measurement(fact_id,revision_id,profile_id,scope,statistic,basis,value,unit)
SELECT id,revision_id,profile_id,'board',CASE unit WHEN 'W' THEN 'cap' ELSE 'throughput' END,
CASE unit WHEN 'W' THEN 'enforced' ELSE 'advertised' END,normalized,unit FROM fact WHERE kind='measurement';
COMMIT;

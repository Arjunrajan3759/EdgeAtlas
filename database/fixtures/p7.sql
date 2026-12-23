-- Only for scripts/p7's disposable database. Retain the seed as a prior release.
DO $$
DECLARE
 actor_id uuid; head uuid; edit_id uuid; rev uuid; prof uuid; src uuid; fid uuid; metric uuid;
 maker_id uuid; family_id uuid; vid uuid;
 maker_name text; label text; suffix text; doc jsonb; port text; units text; precision_label text;
BEGIN
 SELECT id INTO STRICT actor_id FROM account WHERE role='admin';
 INSERT INTO catalogue_release(actor) VALUES(actor_id) RETURNING id INTO head;
 FOR i IN 1..45 LOOP
  suffix:=lpad(i::text,2,'0');
  maker_name:=CASE WHEN i=45 THEN 'Third' WHEN i%2=1 THEN 'Aster' ELSE 'Birch' END;
  label:='Lens '||lpad(((i+1)/2)::text,2,'0');
  vid:=('70000000-0000-4000-8000-0000000000'||suffix)::uuid;
  INSERT INTO manufacturer(slug,name) VALUES(lower(maker_name),maker_name) ON CONFLICT(slug) DO UPDATE SET slug=excluded.slug RETURNING id INTO maker_id;
  INSERT INTO family(maker,slug,name) VALUES(maker_id,'optic','Optic') ON CONFLICT(maker,slug) DO UPDATE SET slug=excluded.slug RETURNING id INTO family_id;
  INSERT INTO variant(id,maker,family_id,edition,part) VALUES(vid,maker_id,family_id,label,'PX-'||suffix);
  doc:=jsonb_build_object('maker',maker_name,'family','Optic','model',label,'part','PX-'||suffix,'category',CASE WHEN i=4 THEN 'accelerator' ELSE 'sbc' END,'host',CASE WHEN i=4 THEN 'true' ELSE 'false' END,'profile',CASE WHEN i=7 THEN 'Turbo' ELSE 'Base' END,'lifecycle','unknown','ai','Inference','url','https://maker.invalid/'||suffix,'title','Sheet '||suffix,'section','Table','retrieved','2026-01-01T00:00:00Z');
  IF i<=40 THEN doc:=doc||jsonb_build_object('seller','Shop','country','IN','currency','INR','bundle','board','amount',CASE WHEN i<=20 THEN '100' ELSE '50' END,'stock','in','observed',now()-interval '1 day','offer_url','https://shop.invalid/'||suffix); END IF;
  INSERT INTO editorial(id,version,state,actor,payload,original_csv,fingerprint) VALUES(gen_random_uuid(),1,'published',actor_id,jsonb_build_array(doc),'','') RETURNING id INTO edit_id;
  PERFORM release_board(doc,head,edit_id,1,actor_id,now());
  UPDATE revision SET aliases=ARRAY['Eagle '||suffix] WHERE variant_id=vid RETURNING id INTO rev;
  SELECT id INTO STRICT prof FROM profile WHERE revision_id=rev;
  SELECT id INTO STRICT src FROM source WHERE url=doc->>'url';
  IF i<=10 OR i=45 THEN
   fid:=attach_claim(rev,NULL,'ram','memory','8589934592','bytes',src,actor_id);
   INSERT INTO memory(fact_id,revision_id,pool,capacity_bytes,sharing) VALUES(fid,rev,'ram',8589934592,'shared');
  END IF;
  FOREACH port IN ARRAY ARRAY['USB','CSI'] LOOP
   CONTINUE WHEN port='CSI' AND i BETWEEN 4 AND 10;
   fid:=attach_claim(rev,NULL,port,'interface',port,NULL,src,actor_id);
   INSERT INTO interface(fact_id,revision_id,protocol,quantity) VALUES(fid,rev,port,1);
  END LOOP;
  CONTINUE WHEN i>8;
  precision_label:=CASE WHEN i=4 THEN 'FP16' ELSE 'INT8' END;
  FOREACH units IN ARRAY ARRAY['FPS','W'] LOOP
   fid:=attach_claim(rev,prof,units,'measurement',CASE WHEN units='FPS' THEN '40' WHEN i=3 THEN '0' ELSE '10' END,units,src,actor_id);
   INSERT INTO measurement(fact_id,revision_id,profile_id,scope,statistic,basis,value,unit,precision_name,sparsity,method)
    VALUES(fid,rev,prof,CASE WHEN i=6 THEN 'chip' ELSE 'board' END,CASE WHEN units='FPS' THEN 'throughput' ELSE 'typical' END,'measured',CASE WHEN units='FPS' THEN 40 WHEN i=3 THEN 0 ELSE 10 END,units,precision_label,CASE WHEN i=5 THEN 'sparse' ELSE 'dense' END,'steady') RETURNING id INTO metric;
   INSERT INTO benchmark(measurement_id,model,version,shape,precision_name,runtime,batch,methodology,conditions)
    VALUES(metric,'Net','1',CASE WHEN i=8 THEN '512' ELSE '224' END,precision_label,'Test',1,'steady','ambient');
  END LOOP;
 END LOOP;
 UPDATE current_release SET release_id=head;
END $$;

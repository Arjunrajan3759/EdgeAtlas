-- Install a new isolated worksheet release, retaining all earlier releases.
DO $$
DECLARE
 actor_id uuid; head uuid; eid uuid; rev uuid; prof uuid; src uuid; fid uuid; metric uuid;
 maker_id uuid; family_id uuid; vid uuid; label text; doc jsonb; units text; val numeric;
BEGIN
 SELECT id INTO STRICT actor_id FROM account WHERE role='admin';
 INSERT INTO catalogue_release(actor) VALUES(actor_id) RETURNING id INTO head;
 INSERT INTO manufacturer(slug,name) VALUES('worksheet','Worksheet') RETURNING id INTO maker_id;
 INSERT INTO family(maker,slug,name) VALUES(maker_id,'scores','Scores') RETURNING id INTO family_id;
 FOR i IN 1..3 LOOP
  label:=chr(64+i);
  vid:=('80000000-0000-4000-8000-00000000000'||i)::uuid;
  INSERT INTO variant(id,maker,family_id,edition,part) VALUES(vid,maker_id,family_id,label,'WS-'||label);
  doc:=jsonb_build_object('maker','Worksheet','family','Scores','model',label,'part','WS-'||label,'category','sbc','host','false','profile','Balanced','lifecycle','active','ai','Inference','url','https://worksheet.invalid/'||label,'title','Worksheet '||label,'section','Table','retrieved','2026-01-01T00:00:00Z','seller','Shop','country','IN','currency','INR','bundle','board','amount',((i+1)*10000)::text,'stock','in','observed',now()-interval '1 day','offer_url','https://shop.invalid/'||label);
  INSERT INTO editorial(id,version,state,actor,payload,original_csv,fingerprint) VALUES(gen_random_uuid(),1,'published',actor_id,jsonb_build_array(doc),'','') RETURNING id INTO eid;
  PERFORM release_board(doc,head,eid,1,actor_id,now());
  SELECT id INTO STRICT rev FROM revision WHERE variant_id=vid;
  SELECT id INTO STRICT prof FROM profile WHERE revision_id=rev;
  SELECT id INTO STRICT src FROM source WHERE url=doc->>'url';
  FOREACH units IN ARRAY ARRAY['FPS','W'] LOOP
   val:=CASE WHEN units='W' THEN 10 WHEN i=1 THEN 30 WHEN i=2 THEN 50 ELSE 60 END;
   fid:=attach_claim(rev,prof,units,'measurement',val::text,units,src,actor_id);
   INSERT INTO measurement(fact_id,revision_id,profile_id,scope,statistic,basis,value,unit,precision_name,sparsity,method)
    VALUES(fid,rev,prof,'board',CASE WHEN units='FPS' THEN 'throughput' ELSE 'typical' END,'measured',val,units,'INT8','dense','steady') RETURNING id INTO metric;
   INSERT INTO benchmark(measurement_id,model,version,shape,precision_name,runtime,batch,methodology,conditions)
    VALUES(metric,'Net','1','224','INT8','Test',1,'steady','ambient');
  END LOOP;
 END LOOP;
 UPDATE current_release SET release_id=head;
END $$;

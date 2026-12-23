-- Fresh synthetic observation for the P3/P4 projection only.
UPDATE offer SET observed=now() WHERE seller='field7';
INSERT INTO evidence(fact_id,source_id,original,unit,reviewer)
SELECT fact_id,md5('source1')::uuid,amount::text,currency,md5('owner1')::uuid
FROM offer WHERE seller='field7';

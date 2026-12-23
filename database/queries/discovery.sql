-- name: Discover :many
-- A single statement sees one release even during a concurrent publication.
SELECT c.release_id,l.variant_id,r.id AS revision_id,r.model,
 (b.display - ARRAY['other_value','other_date','other_url','seller','amount','stock','country','currency','bundle','observed','offer_url'])::jsonb AS board,
 coalesce((SELECT f.state FROM fact f WHERE f.revision_id=r.id AND f.path='ai.peak' LIMIT 1),'unknown')::text AS metric_state,
 o.observed,coalesce(o.amount::text,'')::text AS price,coalesce(o.url,'')::text AS link,coalesce(o.seller,'')::text AS seller,
 ARRAY(SELECT coalesce(mem.capacity_bytes::text,'') FROM memory mem WHERE mem.revision_id=r.id ORDER BY mem.id)::text[] AS capacities,
 ARRAY(SELECT DISTINCT i.protocol FROM interface i JOIN fact f ON f.id=i.fact_id WHERE i.revision_id=r.id AND f.state='known' AND coalesce(i.quantity,1)>0 ORDER BY 1)::text[] AS ports,
 ARRAY(SELECT DISTINCT s.name FROM software s JOIN fact f ON f.id=s.fact_id WHERE s.revision_id=r.id AND f.state='known' AND s.support='native' ORDER BY 1)::text[] AS packages,
 ARRAY(SELECT concat(d.relation,' ',coalesce(d.external_name,d.target::text)) FROM dependency d JOIN fact f ON f.id=d.fact_id WHERE d.revision_id=r.id AND f.state='known' ORDER BY 1)::text[] AS needs,
 (SELECT jsonb_agg(DISTINCT jsonb_build_object('url',s.url,'title',s.title,'date',s.retrieved,'path',f.path))
 FROM fact f JOIN evidence e ON e.fact_id=f.id JOIN source s ON s.id=e.source_id
 WHERE f.revision_id=r.id AND f.state='known' AND f.kind<>'offer' AND s.url LIKE 'https://%')::jsonb AS refs,
 (SELECT jsonb_agg(jsonb_build_object('id',p.id,'name',p.mode,'firmware',p.firmware,'readings',
 (SELECT jsonb_agg(jsonb_build_object('state',f.state,'value',trim_scale(m.value)::text,'unit',m.unit,'scope',m.scope,
 'basis',m.basis,'statistic',m.statistic,'precision',m.precision_name,'sparsity',m.sparsity,'method',m.method,
 'workload',CASE WHEN t.id IS NOT NULL AND t.precision_name=m.precision_name THEN
 jsonb_build_array(t.model,t.version,t.shape,t.precision_name,t.runtime,t.batch,t.methodology,t.conditions)::text END) ORDER BY m.id)
 FROM measurement m JOIN fact f ON f.id=m.fact_id LEFT JOIN benchmark t ON t.measurement_id=m.id
 WHERE m.profile_id=p.id AND EXISTS(SELECT FROM evidence ev WHERE ev.fact_id=f.id))) ORDER BY p.mode)
 FROM profile p WHERE p.revision_id=r.id)::jsonb AS modes
FROM current_release c JOIN listing l ON l.release_id=c.release_id
JOIN revision r ON r.id=l.revision_id JOIN variant v ON v.id=l.variant_id
JOIN manufacturer a ON a.id=v.maker JOIN family fam ON fam.id=v.family_id
JOIN board_snapshot b ON b.revision_id=r.id
LEFT JOIN LATERAL (
 SELECT x.* FROM offer x JOIN fact ofact ON ofact.id=x.fact_id
 WHERE x.revision_id=r.id AND x.country=sqlc.arg(market) AND x.currency=sqlc.arg(money) AND x.bundle=sqlc.arg(package_name)
 AND x.observed BETWEEN sqlc.arg(as_of)::timestamptz-interval '720 hours' AND sqlc.arg(as_of)::timestamptz
 AND x.stock='in' AND ofact.state='known' AND EXISTS(SELECT FROM evidence WHERE fact_id=x.fact_id)
 ORDER BY x.amount,x.observed DESC,x.id LIMIT 1
) o ON true
WHERE r.state='published'
 AND (cardinality(sqlc.arg(ids)::uuid[])=0 OR l.variant_id=ANY(sqlc.arg(ids)::uuid[]))
 AND (cardinality(sqlc.arg(makers)::text[])=0 OR lower(a.name)=ANY(sqlc.arg(makers)::text[]))
 AND (cardinality(sqlc.arg(categories)::text[])=0 OR r.class=ANY(sqlc.arg(categories)::text[]))
 AND (NOT sqlc.arg(standalone)::boolean OR NOT r.host_required)
 AND strpos(lower(regexp_replace(concat_ws(' ',a.name,fam.name,r.model,v.part,array_to_string(r.aliases,' ')), '[[:space:]]+', ' ', 'g')),sqlc.arg(term)::text)>0;

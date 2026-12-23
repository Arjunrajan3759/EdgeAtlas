-- name: Lookup :one
SELECT l.release_id,l.variant_id,r.id AS revision_id,r.model
FROM current_release c JOIN listing l ON l.release_id=c.release_id
JOIN revision r ON r.id=l.revision_id WHERE l.variant_id=$1;

-- name: CreateRevision :one
INSERT INTO revision(variant_id,version,model,class,host_required,reviewer,reviewed,state)
VALUES ($1,$2,$3,$4,$5,$6,now(),'reviewed') RETURNING id;

-- name: CreateRelease :one
INSERT INTO catalogue_release(actor) VALUES ($1) RETURNING id;

-- name: CarryForward :exec
INSERT INTO listing(release_id,variant_id,revision_id)
SELECT sqlc.arg(next_id)::uuid,l.variant_id,l.revision_id FROM listing l
WHERE l.release_id=sqlc.arg(prior_id) AND l.variant_id<>sqlc.arg(changed);

-- name: Publish :one
UPDATE revision SET state='published' WHERE id=$1 AND variant_id=$2 AND state='reviewed' RETURNING id;

-- name: ListRevision :exec
INSERT INTO listing(release_id,variant_id,revision_id) VALUES ($1,$2,$3);

-- name: Advance :execrows
UPDATE current_release SET release_id=sqlc.arg(next_id)
WHERE release_id=sqlc.arg(expected);

-- name: RecordAudit :exec
INSERT INTO audit(actor,action,target_type,target_id,reason,changes)
VALUES ($1,$2,'variant',$3,$4,$5);

-- name: PublicVariant :many
SELECT l.release_id, l.variant_id, r.id AS revision_id, r.model,
       m.id AS memory_id, m.capacity_bytes,
       coalesce(o.currency,'')::text AS currency,
       coalesce(o.amount::text,'')::text AS amount,
       o.observed
FROM current_release c
JOIN listing l ON l.release_id=c.release_id
JOIN revision r ON r.id=l.revision_id
LEFT JOIN memory m ON m.revision_id=r.id
LEFT JOIN LATERAL (
 SELECT offer.currency, offer.amount, offer.observed FROM offer
 JOIN fact f ON f.id=offer.fact_id
 WHERE offer.revision_id=r.id AND f.state='known' AND offer.stock='in'
 AND offer.country='IN' AND offer.currency='INR'
 AND offer.observed BETWEEN now()-interval '720 hours' AND now() AND offer.bundle='board'
 AND EXISTS (SELECT FROM evidence e WHERE e.fact_id=f.id)
 ORDER BY offer.amount,offer.observed DESC,offer.id LIMIT 1
) o ON true
WHERE l.variant_id=$1 AND r.state='published'
ORDER BY m.pool,m.id;

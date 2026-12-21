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

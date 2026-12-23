-- name: LockEditorial :exec
LOCK TABLE editorial IN SHARE ROW EXCLUSIVE MODE;
-- name: HeadRelease :one
SELECT release_id FROM current_release;
-- name: LatestEdit :one
SELECT * FROM editorial WHERE id=$1 ORDER BY version DESC LIMIT 1;
-- name: ReceiptEdit :one
SELECT * FROM editorial WHERE actor=$1 AND receipt_key=$2;
-- name: SaveEdit :exec
INSERT INTO editorial(id,version,state,actor,base,payload,original_csv,receipt_key,fingerprint,job_id)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10);
-- name: ImportDone :one
INSERT INTO job(owner_id,action,operation_key,request_digest,payload,status)
VALUES($1,'import',$2,$3,$4,'succeeded') RETURNING id;
-- name: DuplicateBoard :many
SELECT m.name,v.edition,coalesce(v.part,'')::text AS part FROM variant v JOIN manufacturer m ON v.maker=m.id;
-- name: ReleaseBatch :many
SELECT release_board(b.value,sqlc.arg(next_id)::uuid,e.id,e.version,e.actor,e.at_time)::uuid AS variant_id
FROM editorial e CROSS JOIN LATERAL jsonb_array_elements(e.payload) b WHERE e.id= sqlc.arg(edit_id) AND e.version= sqlc.arg(version);
-- name: CopyListings :exec
INSERT INTO listing(release_id,variant_id,revision_id)
SELECT sqlc.arg(next_id)::uuid,l.variant_id,l.revision_id FROM listing l WHERE l.release_id=sqlc.arg(prior_id);
-- name: Unlist :execrows
DELETE FROM listing l USING revision r WHERE l.revision_id=r.id AND l.release_id= sqlc.arg(next_id) AND l.variant_id= sqlc.arg(variant_id)::uuid AND r.version= sqlc.arg(version)::int;
-- name: StartRelease :exec
INSERT INTO current_release(release_id) VALUES($1);
-- name: EditorialHistory :many
SELECT * FROM editorial e WHERE (e.id= sqlc.arg(target)::uuid OR sqlc.arg(target)::uuid='00000000-0000-0000-0000-000000000000')
AND (e.version= sqlc.arg(version)::int OR sqlc.arg(version)::int=0) AND (e.state<>'preview' OR e.actor= sqlc.arg(viewer))
ORDER BY e.at_time DESC,e.version DESC LIMIT 100;
-- name: RecentAudit :many
SELECT * FROM audit ORDER BY occurred DESC LIMIT 100;
-- name: ReleasedBoards :many
SELECT c.release_id,l.variant_id,l.revision_id,r.version,b.display,count(*) OVER()::int AS total,
 coalesce(f.state,'unknown')::text AS metric_state,
 coalesce(o.seller,'')::text AS seller,coalesce(o.country,'')::text AS country,coalesce(o.currency,'')::text AS currency,
 coalesce(o.amount::text,'')::text AS amount,coalesce(o.stock,'')::text AS stock,o.observed,
 coalesce(o.url,'')::text AS url,coalesce(o.bundle,'')::text AS bundle
FROM current_release c JOIN listing l ON c.release_id=l.release_id JOIN revision r ON r.id=l.revision_id
JOIN board_snapshot b ON b.revision_id=r.id
LEFT JOIN fact f ON f.revision_id=r.id AND f.path='ai.peak'
LEFT JOIN LATERAL (
 SELECT x.* FROM offer x JOIN fact ofact ON ofact.id=x.fact_id
 WHERE x.revision_id=r.id AND x.country= sqlc.arg(market) AND x.currency= sqlc.arg(money) AND x.bundle= sqlc.arg(package_name)
 AND x.observed<= sqlc.arg(as_of)::timestamptz AND ofact.state='known' AND EXISTS(SELECT FROM evidence WHERE fact_id=x.fact_id)
 ORDER BY (x.stock='in' AND x.observed>= sqlc.arg(as_of)::timestamptz-interval '720 hours') DESC,
 x.amount,x.observed DESC,x.id LIMIT 1
) o ON true
WHERE r.state='published' ORDER BY r.model,l.variant_id LIMIT 50 OFFSET sqlc.arg(skip_count);

-- name: MatchRevision :one
SELECT EXISTS(SELECT FROM revision r JOIN variant v ON v.id=r.variant_id JOIN manufacturer m ON m.id=v.maker
 WHERE r.id=$1 AND r.version=$2 AND r.model=$3 AND m.name=$4)::boolean;
-- name: EditAudit :exec
INSERT INTO audit(actor,action,target_type,target_id,reason,changes) VALUES($1,$2,'catalogue',$3,$4,$5);

-- name: ManagedAccounts :many
SELECT id,email,role,active,auth_version FROM account WHERE verified ORDER BY email LIMIT 500;

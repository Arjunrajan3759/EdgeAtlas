-- name: History :many
SELECT id,display FROM snapshot WHERE owner_id=$1 AND NOT archived ORDER BY created DESC,id LIMIT $2;

-- name: Rename :execrows
UPDATE snapshot SET name=$1 WHERE owner_id=$2 AND id=$3;

-- name: Save :one
INSERT INTO snapshot(owner_id,release_id,kind,name,inputs,display)
VALUES ($1,$2,'comparison',$3,$4,$5) RETURNING id;

-- name: SelectItem :exec
INSERT INTO selection(snapshot_id,release_id,revision_id,position) VALUES ($1,$2,$3,$4);

-- name: Enqueue :one
INSERT INTO job(owner_id,action,operation_key,request_digest,payload) VALUES ($1,$2,$3,$4,$5) RETURNING id;

-- name: Dispatch :exec
INSERT INTO outbox(job_id) VALUES ($1);

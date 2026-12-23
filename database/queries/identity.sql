-- name: IdentityByEmail :one
SELECT * FROM account WHERE email=$1;
-- name: IdentityByID :one
SELECT * FROM account WHERE id=$1 FOR UPDATE;
-- name: Register :one
INSERT INTO account(email,password_hash) VALUES($1,$2) ON CONFLICT DO NOTHING RETURNING *;
-- name: Issue :exec
WITH issued AS (
 INSERT INTO token(owner_id,purpose,digest,expires,id) VALUES($1,$2,$3,$4,$5) RETURNING *
), intent AS (
 INSERT INTO job(owner_id,action,operation_key,request_digest,payload,expires)
 SELECT owner_id,'mail',id::text,digest,jsonb_build_object('purpose',purpose),expires FROM issued RETURNING id
)
INSERT INTO outbox(job_id) SELECT id FROM intent;
-- name: Consume :one
UPDATE token SET used_at = @stamp::timestamptz WHERE digest = @digest AND purpose = @purpose AND used_at IS NULL AND expires > @stamp RETURNING owner_id;
-- name: Verify :exec
UPDATE account SET verified=true WHERE id=$1 AND active;
-- name: Rotate :exec
WITH invalid AS (UPDATE token SET used_at=now() WHERE owner_id = @id AND used_at IS NULL AND purpose='reset')
UPDATE account SET auth_version=auth_version+1,password_hash=coalesce(nullif(@hash::text,''),password_hash) WHERE account.id = @id AND active;
-- name: Preferences :one
UPDATE account SET preferences=jsonb_build_object('theme',@theme::text) WHERE account.id = @id RETURNING *;
-- name: LockAdmins :exec
LOCK TABLE account IN SHARE ROW EXCLUSIVE MODE;
-- name: Manage :one
WITH changed AS (
 UPDATE account SET role = @role,active = @active,auth_version=auth_version+1
 WHERE account.id = @id AND account.auth_version = @version AND account.verified
 AND ((@role='admin' AND @active) OR EXISTS(SELECT FROM account WHERE active AND account.verified AND role='admin' AND account.id <> @id))
 RETURNING *
), recorded AS (
 INSERT INTO audit(actor,action,target_type,target_id,reason,changes)
 SELECT @actor,'access','account',id,@reason,jsonb_build_object('role',role,'active',active) FROM changed
)
SELECT auth_version FROM changed;

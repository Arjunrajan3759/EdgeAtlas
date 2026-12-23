-- Run with psql -v ON_ERROR_STOP=1 -v email=... after operator verification.
BEGIN;
LOCK TABLE account IN SHARE ROW EXCLUSIVE MODE;
WITH first_admin AS (
  UPDATE account SET role='admin',auth_version=auth_version+1
  WHERE email=lower(trim(:'email')) AND active AND verified
    AND NOT EXISTS (SELECT FROM account WHERE role='admin')
  RETURNING id
)
INSERT INTO audit(actor,action,target_type,target_id,reason,changes)
SELECT id,'bootstrap','account',id,'Operator bootstrap','{"role":"admin"}'
FROM first_admin;
COMMIT;

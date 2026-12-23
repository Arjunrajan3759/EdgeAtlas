#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
export COMPOSE_PROJECT_NAME="eap3$(openssl rand -hex 6)"
export DB_PASSWORD=$(openssl rand -hex 32)
export DB_ADDR=postgres:5432 REDIS_ADDR=redis:6379 BIND=127.0.0.1 HTTP_PORT=0
unset COMPOSE_FILE
dc=(docker compose -f compose.yaml --env-file /dev/null)
vite="$COMPOSE_PROJECT_NAME-vite"
cleanup(){
  if docker container inspect "$vite" >/dev/null 2>&1; then docker stop "$vite" >/dev/null; fi
  "${dc[@]}" down
}
trap cleanup EXIT
"${dc[@]}" up -d --build --wait --wait-timeout 120
# Use the same Compose project during migrations without reading developer overrides.
export COMPOSE_FILE=compose.yaml COMPOSE_DISABLE_ENV_FILE=1
bash scripts/migrate
sql(){ "${dc[@]}" exec -T postgres psql -X -v ON_ERROR_STOP=1 -U edge -d edge -At; }
test "$(echo 'select count(*) from manufacturer' | sql)" = 0
echo "INSERT INTO manufacturer(id,slug,name) VALUES(md5('maker')::uuid,'test','Test');" | sql
sql <database/fixtures/p2.sql
sql <database/fixtures/preview.sql
docker run -d --rm --network "${COMPOSE_PROJECT_NAME}_default" --name "$vite" edgeatlas-web-tools sh -ec 'node tests/build-probe.mjs; pnpm dev --host 0.0.0.0' >/dev/null
for i in {1..60};do
  if docker logs "$vite" 2>&1 | grep -q 'ready in';then break;fi
  sleep 1
done
docker exec "$vite" node --input-type=module -e '
 import {probe} from "./.probe/probe.js"
 const dev=await probe("http://localhost:5173/rpc")
 const prod=await probe("http://caddy:8080/rpc")
 if(dev!==prod)throw Error("route mismatch")
 console.log("Identical Vite and Caddy results",prod)
'
test "$(echo 'select count(*) from snapshot' | sql)" = 0
base="http://$("${dc[@]}" port caddy 8080)/rpc"
test "$(curl -s -o /dev/null -w '%{http_code}' "$base/unknown")" = 404
"${dc[@]}" stop postgres
curl -fsS "$base/live"
test "$(curl -s -o /dev/null -w '%{http_code}' "$base/ready")" = 503
curl -fsS -H 'Content-Type: application/json' -d '{}' "$base/edgeatlas.v1.HealthService/Live" | grep -q true
for method in HealthService/Ready CatalogueService/GetVariant; do
  body='{}'
  if [[ "$method" == CatalogueService/* ]];then body='{"id":"b139ac7f-ac97-920b-692f-8c70f5ab8753"}';fi
  curl -sS -H 'Content-Type: application/json' -d "$body" "$base/edgeatlas.v1.$method" |grep -q '"unavailable"'
done
"${dc[@]}" up -d --wait --wait-timeout 90
curl -fsS "$base/ready"
"${dc[@]}" logs --no-log-prefix --no-color api | python3 -c '
import json,sys
text=sys.stdin.read()
assert "P3_CANARY" not in text and "variant_ids" not in text
seen=set()
for line in text.splitlines():
    row=json.loads(line)
    if row["msg"]!="rpc": continue
    assert row["request_id"] and row["method"] and row["duration_us"]>=0
    if row["outcome"] not in seen: print(line)
    seen.add(row["outcome"])
assert {"ok","invalid_argument","unauthenticated","failed_precondition","unavailable","not_found"} <= seen
'
echo 'RPC round trip, validation, access, outage and diagnostic checks passed'

#!/usr/bin/env bash
set -euo pipefail
[[ ${COMPOSE_PROJECT_NAME:-} =~ ^eatest[0-9]+$ && $PWD == /tmp/* ]]
dc=(docker compose)
url=http://127.0.0.1:${HTTP_PORT:?}
if DB_PASSWORD='' docker compose config -q 2>missing.log; then exit 1; fi
grep -q 'DB_PASSWORD required' missing.log
if docker compose run --no-deps --rm -e DB_ADDR=invalid -e DB_PASSWORD=canary api >invalid.log 2>&1; then exit 1; fi
grep -q 'invalid DB_ADDR' invalid.log
! grep -q canary invalid.log || exit 1
echo 'Config negatives OK'
for s in postgres redis; do
  docker compose stop "$s"
  curl -fsS "$url/rpc/live"
  test "$(curl -s -o /dev/null -w '%{http_code}' "$url/rpc/ready")" = 503
  if docker compose exec -T worker /worker probe; then exit 1; fi
  docker compose up -d --wait --wait-timeout 90
  curl -fsS "$url/rpc/ready"
  echo "$s recovery OK"
done
sql() { docker compose exec -T postgres psql -U edge -d edge -Atc "$1"; }
sql "COMMENT ON DATABASE edge IS 'p1-marker'"
docker compose down
docker compose up -d --wait --wait-timeout 90
test "$(sql "SELECT shobj_description(oid,'pg_database') FROM pg_database WHERE datname='edge'")" = p1-marker
for s in api worker redis postgres; do
  test -z "$(docker port "$(docker compose ps -q "$s")")"
done
bash scripts/edge integration
echo 'Private ports and persistent marker OK'

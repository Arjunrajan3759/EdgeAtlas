#!/usr/bin/env bash
set -euo pipefail
url=http://127.0.0.1:$(docker compose port caddy 8080 | awk -F: '{print $NF}')
curl -fsS "$url/" | grep EdgeAtlas >/dev/null
for path in live ready; do curl -fsS "$url/rpc/$path"; done
docker compose exec -T worker /worker probe
test "$(docker compose ps --status running -q | wc -l)" = 5
echo 'Five services, startup HTML and probes OK'

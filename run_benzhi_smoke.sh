#!/usr/bin/env bash
set -euo pipefail

tmpdir="$(mktemp -d)"
port="18080"
pid=""
cleanup() {
  if [[ -n "$pid" ]] && kill -0 "$pid" 2>/dev/null; then
    kill "$pid"
    wait "$pid" 2>/dev/null || true
  fi
  rm -r "$tmpdir"
}
trap cleanup EXIT

DATABASE_PATH="$tmpdir/seed.json" HTTP_ADDR="127.0.0.1:$port" go run ./cmd/seed-germination >"$tmpdir/server.log" 2>&1 &
pid="$!"

for _ in {1..50}; do
  if curl -fsS "http://127.0.0.1:$port/health" >"$tmpdir/health.json" 2>/dev/null; then
    break
  fi
  sleep 0.1
done

health="$(cat "$tmpdir/health.json")"
[[ "$health" == *'"status":"ok"'* ]]

batch="$(curl -fsS -X POST "http://127.0.0.1:$port/batches" \
  -H 'Content-Type: application/json' \
  -d '{"number":"SMOKE-001","crop":"水稻","submitted_date":"2026-08-01","tray_count":2,"tray_capacity":50}')"
[[ "$batch" == *'"ID":1'* || "$batch" == *'"id":1'* ]]

trays="$(curl -fsS -X POST "http://127.0.0.1:$port/batches/1/allocate-trays")"
[[ "$trays" == *'"Number":1'* || "$trays" == *'"number":1'* ]]

round="$(curl -fsS -X POST "http://127.0.0.1:$port/batches/1/rounds/1/open")"
[[ "$round" == *'"RoundNo":1'* || "$round" == *'"round_no":1'* ]]

env="$(curl -fsS -X POST "http://127.0.0.1:$port/batches/1/rounds/1/environment" \
  -H 'Content-Type: application/json' \
  -d '{"temperature":25,"humidity":70,"recorder":"smoke"}')"
[[ "$env" == *'"Valid":true'* || "$env" == *'"valid":true'* ]]

summary="$(curl -fsS "http://127.0.0.1:$port/batches/1/summary")"
[[ "$summary" == *'"Batch"'* || "$summary" == *'"batch"'* ]]

echo "benzhi smoke passed"

#!/bin/bash
# Run `bookharvest cards` against the Qwen3.6 server of the Pohadkomat window on L40S.
# Ol1n 2026-12-11: ride along with Pohadkomat's vLLM (no own qctl window), concurrency <= 4.
#   bin/l40s-cards.sh <out-dir> [extra bookharvest cards flags…]
# Waits until the server answers on the VM, opens its own tunnel on :18005, runs, closes the tunnel.
set -u
cd "$(dirname "$0")/.."
OUT=${1:?out dir}; shift
PORT=18005
# PK_READY can be stale from an earlier window; ask the server itself.
echo "$(date '+%F %T') waiting for the qwen36 server (VM 127.0.0.1:8005) on tcloud"
until ssh -o BatchMode=yes -o ConnectTimeout=15 tcloud "curl -sf 127.0.0.1:8005/v1/models >/dev/null" 2>/dev/null; do sleep 60; done
echo "$(date '+%F %T') Pohadkomat server ready"

ssh -o BatchMode=yes -o ExitOnForwardFailure=yes -N -L 127.0.0.1:$PORT:127.0.0.1:8005 tcloud &
TUNNEL=$!
trap 'kill $TUNNEL 2>/dev/null' EXIT
for _ in $(seq 1 30); do curl -sf "127.0.0.1:$PORT/v1/models" >/dev/null && break; sleep 2; done

LITELLM_BASE_URL="http://127.0.0.1:$PORT/v1" LITELLM_API_KEY="" \
  run/bookharvest cards -backend litellm -model qwen36 -out "$OUT" -workers 4 "$@"
echo "$(date '+%F %T') exit $?"

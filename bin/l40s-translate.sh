#!/bin/bash
# Run `bookharvest i18n translate` against a Qwen3.6 vLLM server on L40S (Ol1n 2026-12-17:
# translations on L40S). Waits until the server answers on the VM, opens its own tunnel,
# runs, closes the tunnel. The GPU window itself comes from qctl, never from this script.
#   bin/l40s-translate.sh -lang en -what chapters [-only 01-ctyri-na-klavesnici.qmd]
#   L40S_LLM_PORT=8005 (VM port of the server), L40S_LLM_MODEL=qwen36
set -u
cd "$(dirname "$0")/.."
VMPORT=${L40S_LLM_PORT:-8005}
MODEL=${L40S_LLM_MODEL:-qwen36}
PORT=18006
echo "$(date '+%F %T') waiting for the $MODEL server (VM 127.0.0.1:$VMPORT) on tcloud"
until ssh -o BatchMode=yes -o ConnectTimeout=15 tcloud "curl -sf 127.0.0.1:$VMPORT/v1/models >/dev/null" 2>/dev/null; do sleep 60; done
echo "$(date '+%F %T') server ready"

ssh -o BatchMode=yes -o ExitOnForwardFailure=yes -N -L 127.0.0.1:$PORT:127.0.0.1:$VMPORT tcloud &
TUNNEL=$!
trap 'kill $TUNNEL 2>/dev/null' EXIT
for _ in $(seq 1 30); do curl -sf "127.0.0.1:$PORT/v1/models" >/dev/null && break; sleep 2; done

LITELLM_BASE_URL="http://127.0.0.1:$PORT/v1" LITELLM_API_KEY="" \
  run/bookharvest i18n translate -backend litellm -model "$MODEL" "$@"
echo "$(date '+%F %T') exit $?"

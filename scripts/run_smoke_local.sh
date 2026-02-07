#!/usr/bin/env bash
set -euo pipefail

# Build, run local server, wait for health, run smoke_test.sh, then stop server.
# Usage: scripts/run_smoke_local.sh [base-url]

BASE_URL=${1:-http://localhost:7713}
BIN_DIR=$(pwd)/bin
BIN=${BIN_DIR}/switchlist-ng
LOGFILE=$(mktemp /tmp/switchlist-run.XXXXXX)

mkdir -p "$BIN_DIR"
echo "Building binary -> $BIN"
CGO_ENABLED=1 go build -v -o "$BIN" .

echo "Starting server (logging to $LOGFILE)"
"$BIN" --api --webui &> "$LOGFILE" &
PID=$!

cleanup() {
  echo "Stopping server pid=$PID"
  kill "$PID" || true
  wait "$PID" 2>/dev/null || true
  rm -f "$LOGFILE"
}
trap cleanup EXIT

echo "Waiting for /api/health to be available at $BASE_URL/api/health"
for i in {1..30}; do
  if curl -fsS "$BASE_URL/api/health" >/dev/null 2>&1; then
    echo "Health OK"
    break
  fi
  sleep 1
done

if ! curl -fsS "$BASE_URL/api/health" >/dev/null 2>&1; then
  echo "Server did not become healthy. Last 200 lines of log:"
  tail -n 200 "$LOGFILE"
  exit 2
fi

echo "Running smoke tests against $BASE_URL"
scripts/smoke_test.sh "$BASE_URL"
EXIT_CODE=$?

if [ $EXIT_CODE -ne 0 ]; then
  echo "Smoke tests failed; last 200 lines of log:"
  tail -n 200 "$LOGFILE"
  exit $EXIT_CODE
fi

echo "Smoke tests passed"
exit 0

#!/usr/bin/env bash
set -euo pipefail

# Simple CI smoke test for end-to-end tracing
# - starts the backend (via BACKEND_CMD or default `go run ./main.go`)
# - waits for /api/health on localhost:7713
# - sends a request with a generated W3C `traceparent` header
# - checks the backend log for the trace id

LOG=ci/backend.log
: "${BACKEND_CMD:=}"

# Default BACKEND_CMD: prefer a built artifact under ./dist when available
# Detect OS and find an executable named like 'switchlist' in dist that matches
# the runner OS. Fall back to `go run ./main.go` if none found.
if [ -z "${BACKEND_CMD}" ]; then
  case "$(uname -s)" in
    Linux) os_keyword=linux ;;
    Darwin) os_keyword=darwin ;;
    MINGW*|MSYS*|CYGWIN*|Windows) os_keyword=windows ;;
    *) os_keyword=linux ;;
  esac

  echo "Looking for binary matching: *switchlist* and *$os_keyword*" >&2
  
  BIN=$(find dist -type f -iname "*switchlist*" 2>/dev/null | grep -i "$os_keyword" | grep -v "\.tar\.gz\|\.deb\|\.rpm\|\.apk" | head -n1 || true)
  
  # If not found with OS filter, try any switchlist binary (but exclude archives)
  if [ -z "$BIN" ]; then
    BIN=$(find dist -type f -iname "*switchlist*" 2>/dev/null | grep -v "\.tar\.gz\|\.deb\|\.rpm\|\.apk" | head -n1 || true)
  fi
  
  # Make binary executable if found
  if [ -n "$BIN" ] && [ -f "$BIN" ]; then
    chmod +x "$BIN"
  fi
  
  echo "Found binary: $BIN" >&2
  
  if [ -n "$BIN" ]; then
    BACKEND_CMD="$BIN"
  else
    echo "No binary found in dist, falling back to go run" >&2
    BACKEND_CMD="go run ."
  fi
  # Ensure the backend runs with the API enabled unless the caller already
  # included the flag in `BACKEND_CMD`.
  if [[ "$BACKEND_CMD" != *"--api"* ]]; then
    BACKEND_CMD="$BACKEND_CMD --api"
  fi
fi

rm -f "$LOG"
mkdir -p ci

# Set a valid locale for Fyne (C.UTF-8 is not a valid language tag for Fyne)
export LC_ALL=en_US.UTF-8
export LANG=en_US.UTF-8

echo "Starting backend with: $BACKEND_CMD"
bash -c "$BACKEND_CMD" >"$LOG" 2>&1 &
PID=$!
trap 'kill "$PID" >/dev/null 2>&1 || true' EXIT

echo "Waiting for server to become ready..."
MAX_WAIT=60  # Increase from 30 to 60 seconds to allow for go run compilation time
for i in $(seq 1 $MAX_WAIT); do
  if curl -sSf http://localhost:7713/health >/dev/null 2>&1; then
    echo "Server ready after $i seconds"
    break
  fi
  # Log progress every 10 seconds
  if [ $((i % 10)) -eq 0 ]; then
    echo "Still waiting... ($i/$MAX_WAIT seconds)"
    if [ -f "$LOG" ]; then
      echo "Log so far:"
      tail -n 5 "$LOG"
    fi
  fi
  if [ "$i" -eq $MAX_WAIT ]; then
    echo "Server did not become ready in time; printing logs:" >&2
    # Print the log file with explicit checks
    if [ -f "$LOG" ]; then
      echo "=== Backend logs (last 200 lines) ===" >&2
      tail -n 200 "$LOG" >&2
    else
      echo "(log file not found: $LOG)" >&2
    fi
    # Also check process status
    if ! kill -0 "$PID" 2>/dev/null; then
      echo "(backend process $PID has exited)" >&2
    fi
    exit 2
  fi
  sleep 1
done

# Generate trace id (16 bytes hex) and span id (8 bytes hex)
TRACE_ID=$(python3 - <<'PY'
import secrets
print(secrets.token_hex(16))
PY
)
SPAN_ID=$(python3 - <<'PY'
import secrets
print(secrets.token_hex(8))
PY
)
TRACEP="00-${TRACE_ID}-${SPAN_ID}-01"

echo "Sending request with traceparent: $TRACEP"
curl -s -H "traceparent: $TRACEP" http://localhost:7713/health >/dev/null || true

sleep 1
echo "Checking backend logs for trace id: $TRACE_ID"
if grep -q "$TRACE_ID" "$LOG"; then
  echo "Trace id found in backend logs"
  exit 0
else
  echo "Trace id NOT found in backend logs" >&2
  echo "--- backend log (tail) ---" >&2
  tail -n 200 "$LOG" >&2 || true
  exit 3
fi

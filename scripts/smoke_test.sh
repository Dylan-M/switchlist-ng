#!/usr/bin/env bash
set -euo pipefail

# Simple smoke test for packaged binary/HTTP server health and metrics endpoints.
# Usage: scripts/smoke_test.sh <base-url>
# Example: scripts/smoke_test.sh http://localhost:7713

BASE_URL=${1:-http://localhost:7713}
HEALTH_URL="$BASE_URL/api/health"
METRICS_URL="$BASE_URL/metrics"

echo "Checking health endpoint: $HEALTH_URL"
HTTP_STATUS=$(curl -s -o /dev/null -w "%{http_code}" "$HEALTH_URL" || true)
if [ "$HTTP_STATUS" != "200" ]; then
  echo "FAIL: /api/health returned status $HTTP_STATUS"
  exit 2
fi

echo "Checking metrics endpoint: $METRICS_URL"
METRICS_BODY=$(curl -sS "$METRICS_URL" || true)
if [ -z "$METRICS_BODY" ]; then
  echo "FAIL: /metrics returned empty response"
  exit 3
fi

# Basic sanity: metrics output should contain a HELP line or at least a metric name
if ! echo "$METRICS_BODY" | head -n 20 | grep -E "^# HELP|process_cpu_seconds_total|go_gc_duration_seconds" >/dev/null 2>&1; then
  echo "WARN: metrics content looks unusual; printing first 20 lines for inspection"
  echo "----- METRICS (first 20 lines) -----"
  echo "$METRICS_BODY" | head -n 20
else
  echo "Metrics endpoint returned expected content."
fi

echo "Smoke test OK"
exit 0

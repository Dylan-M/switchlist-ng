#!/usr/bin/env bash
# Manual integration test for logger with trace context

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
TMPDIR=$(mktemp -d)
trap "rm -rf $TMPDIR" EXIT

LOG_FILE="$TMPDIR/test.log"

cat > "$TMPDIR/main_test.go" << 'EOF'
package logger

import (
	"context"
	"os"
	"strings"
	"testing"

	cfgpkg "github.com/Dylan-M/switchlist-ng/internal/config"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestManualIntegration(t *testing.T) {
	logFile := os.Getenv("TEST_LOG_FILE")
	if logFile == "" {
		t.Skip("TEST_LOG_FILE not set")
	}

	// Initialize logger with file output
	cfg := &cfgpkg.Config{
		Logging: cfgpkg.LoggingConfig{
			Level: "info",
			File:  logFile,
		},
		OTel: cfgpkg.OTelConfig{
			Enabled:     false,
			ServiceName: "test-service",
		},
	}

	if err := Init(cfg); err != nil {
		t.Fatalf("Failed to init logger: %v", err)
	}
	defer Close()

	// Set up tracer
	exporter := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exporter))
	defer tp.Shutdown(context.Background())
	otel.SetTracerProvider(tp)

	// Create a span and log with trace context
	tracer := tp.Tracer("test")
	ctx, span := tracer.Start(context.Background(), "test-operation")
	defer span.End()

	// Log with and without trace context
	Info("Message without context")
	traceInfo := WithTrace(ctx)
	Infof("Message with context: %s", traceInfo)

	// Flush
	tp.ForceFlush(context.Background())
}
EOF

cd "$REPO_ROOT"
TEST_LOG_FILE="$LOG_FILE" go test -v "$TMPDIR" -run TestManualIntegration ./internal/logger 2>&1 || true

echo ""
echo "=== Log File Contents ==="
cat "$LOG_FILE"
echo ""

# Verify output
if grep -q "Message without context" "$LOG_FILE"; then
	echo "✓ Regular message logged"
else
	echo "✗ Regular message NOT found"
	exit 1
fi

if grep -q "Message with context" "$LOG_FILE"; then
	echo "✓ Message with context logged"
else
	echo "✗ Message with context NOT found"
	exit 1
fi

if grep -q "trace_id=" "$LOG_FILE"; then
	echo "✓ Trace ID found in log"
else
	echo "✗ Trace ID NOT found in log"
	exit 1
fi

if grep -q "span_id=" "$LOG_FILE"; then
	echo "✓ Span ID found in log"
else
	echo "✗ Span ID NOT found in log"
	exit 1
fi

if grep -q "service.name=test-service" "$LOG_FILE"; then
	echo "✓ Service name found in log"
else
	echo "✗ Service name NOT found in log"
	exit 1
fi

echo ""
echo "=== All manual tests passed! ==="

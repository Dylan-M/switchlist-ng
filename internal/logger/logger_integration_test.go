package logger

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	cfgpkg "github.com/Dylan-M/switchlist-ng/internal/config"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestWithTraceExtractsSpanContext(t *testing.T) {
	// Create a test tracer provider with an in-memory exporter
	exporter := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exporter))
	defer tp.Shutdown(context.Background())

	otel.SetTracerProvider(tp)

	// Create a tracer and start a span
	tracer := tp.Tracer("test")
	ctx, span := tracer.Start(context.Background(), "test-span")
	defer span.End()

	// Extract trace info using WithTrace
	traceInfo := WithTrace(ctx)

	// Verify it contains expected fields
	if !strings.Contains(traceInfo, "trace_id=") {
		t.Fatalf("expected trace_id in WithTrace output: %s", traceInfo)
	}
	if !strings.Contains(traceInfo, "span_id=") {
		t.Fatalf("expected span_id in WithTrace output: %s", traceInfo)
	}
	if !strings.Contains(traceInfo, "service.name=") {
		t.Fatalf("expected service.name in WithTrace output: %s", traceInfo)
	}

	// Verify the trace context is valid by checking the extracted values are not zero
	if strings.Contains(traceInfo, "trace_id=00000000000000000000000000000000") {
		t.Fatalf("trace_id appears to be zero/invalid: %s", traceInfo)
	}
}

func TestWithTraceEmptyOnNilContext(t *testing.T) {
	result := WithTrace(nil)
	if result != "" {
		t.Fatalf("expected empty string for nil context, got: %s", result)
	}
}

func TestWithTraceEmptyOnInvalidContext(t *testing.T) {
	result := WithTrace(context.Background())
	if result != "" {
		t.Fatalf("expected empty string for context with no span, got: %s", result)
	}
}

func TestLogFileOutput(t *testing.T) {
	// Create temporary log file
	tmpDir := t.TempDir()
	logFile := filepath.Join(tmpDir, "test.log")

	// Initialize logger with file output
	cfg := &cfgpkg.Config{
		Logging: cfgpkg.LoggingConfig{Level: "info", File: logFile},
		OTel:    cfgpkg.OTelConfig{Enabled: false},
	}

	if err := Init(cfg); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	defer Close()

	// Log messages
	Info("test info message")
	Error("test error message")
	Debug("test debug message")

	// Read log file
	data, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, "[INFO]") || !strings.Contains(content, "test info message") {
		t.Fatalf("info message not found in log file: %s", content)
	}
	if !strings.Contains(content, "[ERROR]") || !strings.Contains(content, "test error message") {
		t.Fatalf("error message not found in log file: %s", content)
	}
}

func TestServiceNameFromConfig(t *testing.T) {
	customServiceName := "my-custom-service"
	cfg := &cfgpkg.Config{
		Logging: cfgpkg.LoggingConfig{Level: "info"},
		OTel:    cfgpkg.OTelConfig{Enabled: false, ServiceName: customServiceName},
	}

	if err := Init(cfg); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Verify service name is stored
	if serviceName != customServiceName {
		t.Fatalf("expected service name %q, got %q", customServiceName, serviceName)
	}
}

func TestFormattedLogging(t *testing.T) {
	var buf safeBuffer
	InfoLog = log.New(&buf, "[INFO] ", 0)
	ErrorLog = log.New(&buf, "[ERROR] ", 0)

	Infof("value=%d, text=%s", 42, "hello")
	Errorf("error code=%d", 500)

	output := buf.String()
	if !strings.Contains(output, "value=42") || !strings.Contains(output, "text=hello") {
		t.Fatalf("formatted info log incorrect: %s", output)
	}
	if !strings.Contains(output, "error code=500") {
		t.Fatalf("formatted error log incorrect: %s", output)
	}
}

func TestDefaultServiceName(t *testing.T) {
	cfg := &cfgpkg.Config{
		Logging: cfgpkg.LoggingConfig{Level: "info"},
		OTel:    cfgpkg.OTelConfig{Enabled: false},
	}

	if err := Init(cfg); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Default should be "switchlist-ng"
	if serviceName != "switchlist-ng" {
		t.Fatalf("expected default service name 'switchlist-ng', got %q", serviceName)
	}
}

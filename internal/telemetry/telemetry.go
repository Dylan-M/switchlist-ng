package telemetry

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"

	cfgpkg "github.com/Dylan-M/switchlist-ng/internal/config"
)

// TracerProvider holds the configured provider so the caller can shutdown.
type TracerProvider struct {
	tp *sdktrace.TracerProvider
}

// Init initializes OTel tracing if enabled in config. Returns a provider to shut down later.
func Init(ctx context.Context, cfg *cfgpkg.Config) (*TracerProvider, error) {
	// Always set up the propagator to extract trace context from headers,
	// even if we're not exporting traces. This allows log entries to include trace IDs.
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	if cfg == nil || !cfg.OTel.Enabled {
		return nil, nil
	}
	addr := cfg.OTel.OTLPAddress
	if addr == "" {
		addr = "localhost:4317"
	}
	exporter, err := otlptracegrpc.New(ctx, otlptracegrpc.WithEndpoint(addr), otlptracegrpc.WithDialOption(grpc.WithTransportCredentials(insecure.NewCredentials())))
	if err != nil {
		return nil, fmt.Errorf("failed to create otlp exporter: %w", err)
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(cfg.OTel.ServiceName),
		),
	)
	if err != nil {
		return nil, err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)
	// Propagator was already set above to always extract trace context from headers
	return &TracerProvider{tp: tp}, nil
}

// Shutdown flushes and closes the tracer provider.
func (t *TracerProvider) Shutdown(ctx context.Context) error {
	if t == nil || t.tp == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return t.tp.Shutdown(ctx)
}

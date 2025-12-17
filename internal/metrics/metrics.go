package metrics

import (
    "github.com/prometheus/client_golang/prometheus"
)

var (
    // Assignment metrics
    AssignmentAttempts    prometheus.Counter
    AssignmentErrors      prometheus.Counter
    AssignmentDuration    prometheus.Histogram

    // Exporter metrics
    ExportRequests            prometheus.Counter
    ExportDuration           prometheus.Histogram
    ExportUncompressedBytes  prometheus.Counter
    ExportCompressedBytes    prometheus.Counter

    // Importer metrics
    ImportRequests     prometheus.Counter
    ImportDuration     prometheus.Histogram
    ImportConflicts    prometheus.Counter
    ImportErrors       prometheus.Counter
)

// Register registers domain Prometheus metrics. Call once when metrics are enabled.
func Register() {
    AssignmentAttempts = prometheus.NewCounter(prometheus.CounterOpts{
        Name: "assignment_attempts_total",
        Help: "Number of assignment operations attempted",
    })
    AssignmentErrors = prometheus.NewCounter(prometheus.CounterOpts{
        Name: "assignment_errors_total",
        Help: "Number of errors observed during assignment operations",
    })
    AssignmentDuration = prometheus.NewHistogram(prometheus.HistogramOpts{
        Name:    "assignment_duration_seconds",
        Help:    "Duration of assignment operations",
        Buckets: prometheus.DefBuckets,
    })

    ExportRequests = prometheus.NewCounter(prometheus.CounterOpts{
        Name: "export_requests_total",
        Help: "Number of export operations",
    })
    ExportDuration = prometheus.NewHistogram(prometheus.HistogramOpts{
        Name:    "export_duration_seconds",
        Help:    "Duration of export operations",
        Buckets: prometheus.DefBuckets,
    })
    ExportUncompressedBytes = prometheus.NewCounter(prometheus.CounterOpts{
        Name: "export_uncompressed_bytes_total",
        Help: "Total bytes of uncompressed exports",
    })
    ExportCompressedBytes = prometheus.NewCounter(prometheus.CounterOpts{
        Name: "export_compressed_bytes_total",
        Help: "Total bytes of compressed exports",
    })

    ImportRequests = prometheus.NewCounter(prometheus.CounterOpts{
        Name: "import_requests_total",
        Help: "Number of import operations",
    })
    ImportDuration = prometheus.NewHistogram(prometheus.HistogramOpts{
        Name:    "import_duration_seconds",
        Help:    "Duration of import operations",
        Buckets: prometheus.DefBuckets,
    })
    ImportConflicts = prometheus.NewCounter(prometheus.CounterOpts{
        Name: "import_conflicts_total",
        Help: "Number of import conflicts detected",
    })
    ImportErrors = prometheus.NewCounter(prometheus.CounterOpts{
        Name: "import_errors_total",
        Help: "Number of import errors",
    })

    // Register all metrics
    prometheus.MustRegister(
        AssignmentAttempts, AssignmentErrors, AssignmentDuration,
        ExportRequests, ExportDuration, ExportUncompressedBytes, ExportCompressedBytes,
        ImportRequests, ImportDuration, ImportConflicts, ImportErrors,
    )
}

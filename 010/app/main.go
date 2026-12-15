package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

// Four Golden Signals Metrics (Prometheus)
var (
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total HTTP requests (Traffic & Errors).",
		},
		[]string{"method", "route", "status"},
	)
	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name: "http_request_duration_seconds",
			Help: "HTTP request latency in seconds (Latency + Exemplars).",
		},
		[]string{"method", "route", "status"},
	)
	httpInFlightRequests = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "http_in_flight_requests",
			Help: "Currently active HTTP requests (Saturation).",
		},
	)
)

func main() {
	ctx := context.Background()
	serviceName := envOrDefault("SERVICE_NAME", "hello-observability")
	tempoEndpoint := envOrDefault("TEMPO_ENDPOINT", "localhost:4317")
	lokiURL := envOrDefault("LOKI_URL", "http://localhost:3100/otlp/v1/logs")

	if err := initTelemetry(ctx, serviceName, tempoEndpoint, lokiURL); err != nil {
		slog.Error("failed to init telemetry", "err", err)
		os.Exit(1)
	}
	tracer := otel.Tracer(serviceName)

	mux := http.NewServeMux()

	// 1. /hello -> Normal traffic + child span ("db.lookup")
	mux.Handle("GET /hello", instrument("/hello", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		name := r.URL.Query().Get("name")
		if name == "" {
			name = "World"
		}

		_, span := tracer.Start(ctx, "db.lookup")
		time.Sleep(20 * time.Millisecond)
		span.End()

		slog.InfoContext(ctx, "served hello request", "name", name)
		_, _ = fmt.Fprintf(w, "Hello, %s! (trace_id=%s)\n", name, traceID(ctx))
	}))

	// 2. /slow -> Simulates high latency (300-900ms) & concurrent load
	mux.Handle("GET /slow", instrument("/slow", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		delay := time.Duration(300+rand.IntN(600)) * time.Millisecond

		_, span := tracer.Start(ctx, "payment.authorize")
		time.Sleep(delay)
		span.End()

		slog.WarnContext(ctx, "slow request finished", "duration_ms", delay.Milliseconds())
		_, _ = fmt.Fprintf(w, "Slow response after %dms (trace_id=%s)\n", delay.Milliseconds(), traceID(ctx))
	}))

	// 3. /error -> Simulates client error (?code=400) vs. critical server error (?code=500)
	mux.Handle("GET /error", instrument("/error", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		code := http.StatusInternalServerError
		if c, err := strconv.Atoi(r.URL.Query().Get("code")); err == nil && c >= 400 && c <= 599 {
			code = c
		}

		if code >= 500 {
			err := errors.New("database connection failed")
			span := trace.SpanFromContext(ctx)
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			slog.ErrorContext(ctx, "critical server error", "status", code, "err", err)
		} else {
			slog.WarnContext(ctx, "client error", "status", code)
		}

		w.WriteHeader(code)
		_, _ = fmt.Fprintf(w, "Error %d (trace_id=%s)\n", code, traceID(ctx))
	}))

	// Prometheus scrape endpoint (EnableOpenMetrics exposes Trace Exemplars)
	mux.Handle("GET /metrics", promhttp.HandlerFor(
		prometheus.DefaultGatherer,
		promhttp.HandlerOpts{EnableOpenMetrics: true},
	))

	slog.Info("listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		slog.Error("server stopped", "err", err)
	}
}

// instrument wraps an HTTP handler with OpenTelemetry tracing and Prometheus Golden Signal metrics.
func instrument(route string, next http.HandlerFunc) http.Handler {
	return otelhttp.NewHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		httpInFlightRequests.Inc()
		defer httpInFlightRequests.Dec()

		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next(rec, r)

		statusStr := strconv.Itoa(rec.status)
		duration := time.Since(start).Seconds()

		httpRequestsTotal.WithLabelValues(r.Method, route, statusStr).Inc()

		obs := httpRequestDuration.WithLabelValues(r.Method, route, statusStr)
		if ex, ok := obs.(prometheus.ExemplarObserver); ok && traceID(r.Context()) != "" {
			ex.ObserveWithExemplar(duration, prometheus.Labels{"traceID": traceID(r.Context())})
		} else {
			obs.Observe(duration)
		}
	}), "GET "+route)
}

// initTelemetry sets up OpenTelemetry Traces (Tempo) and Logs (stdout JSON + Loki).
func initTelemetry(ctx context.Context, serviceName, tempoEndpoint, lokiURL string) error {
	res := resource.NewWithAttributes("", attribute.String("service.name", serviceName))

	traceExp, err := otlptracegrpc.New(ctx, otlptracegrpc.WithEndpoint(tempoEndpoint), otlptracegrpc.WithInsecure())
	if err != nil {
		return err
	}
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithBatcher(traceExp), sdktrace.WithResource(res)))

	logExp, err := otlploghttp.New(ctx, otlploghttp.WithEndpointURL(lokiURL), otlploghttp.WithInsecure())
	if err != nil {
		return err
	}
	lp := sdklog.NewLoggerProvider(sdklog.WithProcessor(sdklog.NewBatchProcessor(logExp)), sdklog.WithResource(res))

	stdout := slog.NewJSONHandler(os.Stdout, nil)
	loki := otelslog.NewHandler(serviceName, otelslog.WithLoggerProvider(lp))
	slog.SetDefault(slog.New(slog.NewMultiHandler(stdout, loki)))
	return nil
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func traceID(ctx context.Context) string {
	if sc := trace.SpanFromContext(ctx).SpanContext(); sc.IsValid() {
		return sc.TraceID().String()
	}
	return ""
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

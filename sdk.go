// Package resilientotel provides isolated OpenTelemetry providers and safe HTTP instrumentation.
package resilientotel

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	otelmetric "go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

type Config struct {
	Service, Version, Environment string
	Console                       io.Writer
	Export                        bool
	Sampling                      *float64
	ExtraSensitive                []string
	Baggage                       bool
}
type SDK struct {
	logger   *slog.Logger
	scrub    Scrubber
	tracer   trace.Tracer
	prop     propagation.TextMapPropagator
	count    otelmetric.Int64Counter
	duration otelmetric.Float64Histogram
	active   otelmetric.Int64UpDownCounter
	stops    []func(context.Context) error
	once     sync.Once
	result   error
}

// New does not replace global providers. Export opts into OTLP gRPC using OTEL_*.
func New(ctx context.Context, c Config) (*SDK, error) {
	if c.Service == "" {
		c.Service = os.Getenv("OTEL_SERVICE_NAME")
	}
	if c.Service == "" {
		return nil, errors.New("missing service")
	}
	ratio := 1.0
	if c.Sampling != nil {
		ratio = *c.Sampling
	} else if raw := os.Getenv("OTEL_TRACES_SAMPLER_ARG"); raw != "" {
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return nil, errors.New("invalid sampling")
		}
		ratio = v
	}
	if !(ratio >= 0 && ratio <= 1) {
		return nil, errors.New("invalid sampling")
	}
	s := &SDK{scrub: Scrubber{Extra: append([]string(nil), c.ExtraSensitive...)}, prop: propagation.TraceContext{}}
	if c.Baggage {
		s.prop = propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{})
	}
	res := resource.NewSchemaless(attribute.String("service.name", clean(c.Service)), attribute.String("service.version", clean(c.Version)), attribute.String("deployment.environment.name", clean(c.Environment)))
	var handlers []slog.Handler
	if c.Console != nil {
		handlers = append(handlers, slog.NewJSONHandler(c.Console, nil))
	}
	tpOpts := []sdktrace.TracerProviderOption{sdktrace.WithResource(res), sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(ratio)))}
	mpOpts := []metric.Option{metric.WithResource(res)}
	if strings.EqualFold(os.Getenv("OTEL_SDK_DISABLED"), "true") {
		tpOpts = append(tpOpts, sdktrace.WithSampler(sdktrace.NeverSample()))
	} else if c.Export {
		te, err := otlptracegrpc.New(ctx)
		if err != nil {
			return nil, errors.New("trace exporter unavailable")
		}
		me, err := otlpmetricgrpc.New(ctx)
		if err != nil {
			te.Shutdown(ctx)
			return nil, errors.New("metric exporter unavailable")
		}
		le, err := otlploggrpc.New(ctx)
		if err != nil {
			te.Shutdown(ctx)
			me.Shutdown(ctx)
			return nil, errors.New("log exporter unavailable")
		}
		lp := sdklog.NewLoggerProvider(sdklog.WithResource(res), sdklog.WithProcessor(sdklog.NewBatchProcessor(le)))
		handlers = append(handlers, otelslog.NewHandler(c.Service, otelslog.WithLoggerProvider(lp)))
		s.stops = append(s.stops, lp.Shutdown)
		tpOpts = append(tpOpts, sdktrace.WithBatcher(te))
		mpOpts = append(mpOpts, metric.WithReader(metric.NewPeriodicReader(me)))
	}
	tp := sdktrace.NewTracerProvider(tpOpts...)
	mp := metric.NewMeterProvider(mpOpts...)
	s.stops = append(s.stops, tp.Shutdown, mp.Shutdown)
	s.tracer = tp.Tracer("resilientotel")
	meter := mp.Meter("resilientotel")
	s.count, _ = meter.Int64Counter("http.requests.total")
	s.duration, _ = meter.Float64Histogram("http.request.duration", otelmetric.WithUnit("ms"))
	s.active, _ = meter.Int64UpDownCounter("http.requests.active")
	s.logger = slog.New(slog.NewMultiHandler(handlers...))
	return s, nil
}

// Log serializes complex attributes after redaction. Use constant messages and keys.
func (s *SDK) Log(ctx context.Context, level slog.Level, msg string, fields map[string]any) {
	sc := trace.SpanContextFromContext(ctx)
	attrs := []slog.Attr{slog.String("signal", "log")}
	if sc.IsValid() {
		attrs = append(attrs, slog.String("trace_id", sc.TraceID().String()), slog.String("span_id", sc.SpanID().String()))
	}
	for k, v := range s.scrub.Fields(fields) {
		switch k {
		case "signal", "trace_id", "span_id", "time", "level", "msg":
			continue
		}
		switch v.(type) {
		case map[string]any, []any:
			v = serialize(v)
		}
		attrs = append(attrs, slog.Any(k, v))
	}
	s.logger.LogAttrs(ctx, level, clean(msg), attrs...)
}

// Shutdown drains all providers once, bounded even for a background context.
func (s *SDK) Shutdown(ctx context.Context) error {
	s.once.Do(func() {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		var wg sync.WaitGroup
		errs := make([]error, len(s.stops))
		for i, stop := range s.stops {
			wg.Go(func() { errs[i] = stop(ctx) })
		}
		wg.Wait()
		s.result = errors.Join(errs...)
	})
	return s.result
}

package resilientotel

import (
	"context"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"log/slog"
	"net/http"
	"time"
)

func (s *SDK) start(ctx context.Context, method, target string, kind trace.SpanKind) (context.Context, func(int)) {
	switch method {
	case "GET", "POST", "HEAD", "OPTIONS", "PUT", "DELETE", "PATCH", "CONNECT", "TRACE":
	default:
		method = "OTHER"
	}
	start := time.Now()
	ctx, span := s.tracer.Start(ctx, "HTTP "+method, trace.WithSpanKind(kind), trace.WithAttributes(attribute.String("http.request.method", method)))
	s.active.Add(ctx, 1)
	s.Log(ctx, slog.LevelInfo, "HTTP", map[string]any{"operation": "request", "target": target, "method": method})
	return ctx, func(status int) {
		defer span.End()
		elapsed := float64(time.Since(start)) / float64(time.Millisecond)
		s.active.Add(ctx, -1)
		s.count.Add(ctx, 1)
		s.duration.Record(ctx, elapsed)
		operation := "response"
		level := slog.LevelInfo
		if status > 0 {
			span.SetAttributes(attribute.Int("http.response.status_code", status))
		}
		if status == 0 || status >= 500 || kind == trace.SpanKindClient && status >= 400 {
			operation = "error"
			level = slog.LevelError
			span.SetStatus(codes.Error, "HTTP")
		}
		s.Log(ctx, level, "HTTP", map[string]any{"operation": operation, "target": target, "method": method, "status": status, "duration_ms": elapsed})
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 && (code >= 200 || code == 101) {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}
func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = 200
	}
	return w.ResponseWriter.Write(b)
}

// Middleware records status and method. Raw paths, headers and bodies are omitted.
func (s *SDK) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := s.prop.Extract(r.Context(), propagation.HeaderCarrier(r.Header))
		ctx, finish := s.start(ctx, r.Method, "client", trace.SpanKindServer)
		rec := &statusWriter{ResponseWriter: w}
		completed := false
		defer func() {
			if !completed {
				finish(0)
				return
			}
			if rec.status == 0 {
				rec.status = 200
			}
			finish(rec.status)
		}()
		next.ServeHTTP(rec, r.WithContext(ctx))
		completed = true
	})
}

type transport struct {
	sdk  *SDK
	next http.RoundTripper
}

// Transport instruments one round trip through response headers, preserving body ownership.
func (s *SDK) Transport(next http.RoundTripper) http.RoundTripper {
	if next == nil {
		next = http.DefaultTransport
	}
	return transport{s, next}
}
func (t transport) RoundTrip(r *http.Request) (*http.Response, error) {
	ctx, finish := t.sdk.start(r.Context(), r.Method, "external", trace.SpanKindClient)
	status := 0
	defer func() { finish(status) }()
	clone := r.Clone(ctx)
	if clone.Header == nil {
		clone.Header = make(http.Header)
	}
	t.sdk.prop.Inject(ctx, propagation.HeaderCarrier(clone.Header))
	res, err := t.next.RoundTrip(clone)
	if res != nil && err == nil {
		status = res.StatusCode
	}
	return res, err
}

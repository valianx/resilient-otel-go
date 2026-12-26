package resilientotel

import (
	"context"
	logs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	metrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	traces "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/grpc"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

type traceReceiver struct {
	traces.UnimplementedTraceServiceServer
	ok atomic.Bool
}

func (s *traceReceiver) Export(_ context.Context, r *traces.ExportTraceServiceRequest) (*traces.ExportTraceServiceResponse, error) {
	s.ok.Store(len(r.ResourceSpans) > 0 && !strings.Contains(r.String(), "do-not-export"))
	return &traces.ExportTraceServiceResponse{}, nil
}

type metricReceiver struct {
	metrics.UnimplementedMetricsServiceServer
	ok atomic.Bool
}

func (s *metricReceiver) Export(_ context.Context, r *metrics.ExportMetricsServiceRequest) (*metrics.ExportMetricsServiceResponse, error) {
	s.ok.Store(strings.Contains(r.String(), "http.requests.total") && !strings.Contains(r.String(), "do-not-export"))
	return &metrics.ExportMetricsServiceResponse{}, nil
}

type logReceiver struct {
	logs.UnimplementedLogsServiceServer
	ok atomic.Bool
}

func (s *logReceiver) Export(_ context.Context, r *logs.ExportLogsServiceRequest) (*logs.ExportLogsServiceResponse, error) {
	s.ok.Store(strings.Contains(r.String(), Redacted) && !strings.Contains(r.String(), "do-not-export"))
	return &logs.ExportLogsServiceResponse{}, nil
}
func TestExport(t *testing.T) {
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	server := grpc.NewServer()
	tr, mt, lg := new(traceReceiver), new(metricReceiver), new(logReceiver)
	traces.RegisterTraceServiceServer(server, tr)
	metrics.RegisterMetricsServiceServer(server, mt)
	logs.RegisterLogsServiceServer(server, lg)
	go server.Serve(l)
	defer server.Stop()
	t.Setenv("OTEL_SDK_DISABLED", "false")
	t.Setenv("OTEL_TRACES_SAMPLER_ARG", "1")
	for _, k := range []string{"", "_TRACES", "_LOGS", "_METRICS"} {
		t.Setenv("OTEL_EXPORTER_OTLP"+k+"_HEADERS", "")
		t.Setenv("OTEL_EXPORTER_OTLP"+k+"_ENDPOINT", "http://"+l.Addr().String())
	}
	s, e := New(t.Context(), Config{Service: "test", Export: true})
	if e != nil {
		t.Fatal(e)
	}
	s.Log(t.Context(), 0, "test", map[string]any{"body": map[string]any{"authorization": "do-not-export"}})
	s.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/do-not-export", nil))
	if err := s.Shutdown(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !tr.ok.Load() || !mt.ok.Load() || !lg.ok.Load() {
		t.Fatal(tr.ok.Load(), mt.ok.Load(), lg.ok.Load())
	}
}

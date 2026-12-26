package resilientotel

import (
	"bytes"
	"context"
	"encoding/json"
	"go.opentelemetry.io/otel/trace"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestScrub(t *testing.T) {
	var out bytes.Buffer
	s, e := New(t.Context(), Config{Service: "test", Console: &out, ExtraSensitive: []string{"customer"}})
	if e != nil {
		t.Fatal(e)
	}
	defer s.Shutdown(t.Context())
	nested := map[string]any{"aPi-KeY": "dont-print", "customER": "dont-print", "label": "ok", "deep": []any{map[string]any{"password": "dont-print"}}}
	nested["cycle"] = nested
	s.Log(t.Context(), slog.LevelInfo, "Bearer dont-print", map[string]any{"data": nested, "value": struct{ X string }{"dont-print"}, "signal": "dont-print", "link": "https://example.test/?secret=dont-print"})
	if strings.Contains(out.String(), "dont-print") || !strings.Contains(out.String(), "[REDACTED]") || nested["aPi-KeY"] != "dont-print" {
		t.Fatal(out.String())
	}
	var record map[string]any
	if json.Unmarshal(out.Bytes(), &record) != nil || record["signal"] != "log" || !strings.Contains(record["data"].(string), "ok") {
		t.Fatal(record)
	}
}
func TestPropagation(t *testing.T) {
	t.Setenv("OTEL_SDK_DISABLED", "false")
	var out bytes.Buffer
	s, e := New(t.Context(), Config{Service: "test", Console: &out})
	if e != nil {
		t.Fatal(e)
	}
	h := s.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sc := trace.SpanContextFromContext(r.Context())
		if !sc.IsValid() || sc.TraceID().String() != "11111111111111111111111111111111" {
			t.Error(sc)
		}
		if _, ok := w.(interface{ Unwrap() http.ResponseWriter }); !ok {
			t.Error("unwrap")
		}
		w.WriteHeader(503)
	}))
	r := httptest.NewRequest("GET", "/dont-print?secret=dont-print", nil)
	r.Header.Set("Authorization", "dont-print")
	r.Header.Set("traceparent", "00-11111111111111111111111111111111-2222222222222222-01")
	h.ServeHTTP(httptest.NewRecorder(), r)
	if strings.Contains(out.String(), "dont-print") || !strings.Contains(out.String(), "503") {
		t.Fatal(out.String())
	}
	if s.Shutdown(t.Context()) != nil || s.Shutdown(t.Context()) != nil {
		t.Fatal("shutdown")
	}
}

func TestDisabledAndPanic(t *testing.T) {
	t.Setenv("OTEL_SDK_DISABLED", "true")
	var logs bytes.Buffer
	s, e := New(t.Context(), Config{Service: "demo", Export: true, Console: &logs})
	if e != nil {
		t.Fatal(e)
	}
	defer s.Shutdown(context.Background())
	defer func() {
		if recover() == nil || strings.Contains(logs.String(), "private") || !strings.Contains(logs.String(), "error") {
			t.Error(logs.String())
		}
	}()
	s.Middleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("private") })).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
}
func TestSampling(t *testing.T) {
	t.Setenv("OTEL_TRACES_SAMPLER_ARG", "NaN")
	if _, e := New(t.Context(), Config{Service: "test"}); e == nil {
		t.Fatal("invalid sampling")
	}
}

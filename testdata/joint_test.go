package joint_test

import (
	"bytes"
	rh "github.com/valianx/resilient-http-go"
	ro "github.com/valianx/resilient-otel-go"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestJoint(t *testing.T) {
	var buf bytes.Buffer
	sdk, err := ro.New(t.Context(), ro.Config{Service: "joint", Console: &buf})
	if err != nil {
		t.Fatal(err)
	}
	defer sdk.Shutdown(t.Context())
	var calls atomic.Int32
	server := httptest.NewServer(sdk.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("traceparent") == "" || r.Header.Get("Idempotency-Key") != "sensitive-value" {
			t.Error("headers")
		}
		if calls.Add(1) == 1 {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(201)
	})))
	defer server.Close()
	client, err := rh.New(rh.Options{Transport: sdk.Transport(nil), Attempts: 2, InitialDelay: time.Millisecond, RetryWrites: true})
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest("POST", server.URL+"/sensitive-value", strings.NewReader("sensitive-value"))
	req.Header.Set("Idempotency-Key", "sensitive-value")
	res, err := client.Do(req)
	if err != nil || res.Attempts != 2 || res.Status != 201 {
		t.Fatal(res, err)
	}
	if req.Header.Get("traceparent") != "" || strings.Contains(buf.String(), "sensitive-value") || !strings.Contains(buf.String(), "503") {
		t.Fatal(buf.String())
	}
}

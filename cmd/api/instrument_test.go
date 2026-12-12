package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/julienschmidt/httprouter"
	"github.com/prometheus/client_golang/prometheus"
)

func newInstrumentedApp(t *testing.T) (*application, *bytes.Buffer) {
	t.Helper()
	logs := &bytes.Buffer{}
	app := &application{logger: slog.New(slog.NewJSONHandler(logs, nil))}
	app.registerMetrics(prometheus.NewRegistry())
	return app, logs
}

func serve(h http.Handler, method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec
}

func TestInstrument_RecordsTemplateAndStatus(t *testing.T) {
	app, logs := newInstrumentedApp(t)
	r := httprouter.New()
	app.handle(r, "GET", "/api/articles/:slug/comments", func(w http.ResponseWriter, _ *http.Request, _ httprouter.Params) {
		_, _ = io.WriteString(w, "ok")
	})
	app.handle(r, "POST", "/api/users", func(w http.ResponseWriter, _ *http.Request, _ httprouter.Params) {
		w.WriteHeader(http.StatusUnprocessableEntity)
	})

	serve(r, "GET", "/api/articles/some-slug/comments?token=x")
	serve(r, "POST", "/api/users")

	assertSeries(t, app.registry, []string{
		`method="GET",route="/api/articles/:slug/comments",status="200"`,
		`method="POST",route="/api/users",status="422"`,
	})

	out := logs.String()
	if strings.Contains(out, "some-slug") || strings.Contains(out, "token=x") {
		t.Errorf("log leaks path or query: %s", out)
	}
	var line map[string]any
	if err := json.Unmarshal([]byte(strings.Split(strings.TrimSpace(out), "\n")[0]), &line); err != nil {
		t.Fatal(err)
	}
	if line["msg"] != "request" || line["method"] != "GET" ||
		line["route"] != "/api/articles/:slug/comments" || line["status"] != float64(200) || line["bytes"] != float64(2) {
		t.Errorf("unexpected log line: %v", line)
	}
	if _, ok := line["duration_ms"]; !ok {
		t.Errorf("duration_ms missing: %v", line)
	}
}

func assertSeries(t *testing.T, reg *prometheus.Registry, want []string) {
	t.Helper()
	mfs, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, mf := range mfs {
		if mf.GetName() != "http_request_duration_seconds" {
			continue
		}
		for _, m := range mf.GetMetric() {
			var parts []string
			for _, l := range m.GetLabel() {
				parts = append(parts, l.GetName()+`="`+l.GetValue()+`"`)
			}
			got = append(got, strings.Join(parts, ","))
		}
	}
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("series = %v, want %v", got, want)
	}
}

func TestInstrument_ExoticMethodBecomesOther(t *testing.T) {
	app, logs := newInstrumentedApp(t)
	serve(app.routes(), "XYZ1", "/api/nope")
	serve(app.routes(), "XYZ2", "/api/nope2")

	assertSeries(t, app.registry, []string{`method="OTHER",route="unmatched",status="404"`})
	if strings.Contains(logs.String(), "XYZ") {
		t.Errorf("log contains raw method: %s", logs.String())
	}
}

func TestInstrument_UnmatchedAndMetricsEndpoint(t *testing.T) {
	app, _ := newInstrumentedApp(t)
	h := app.routes()

	if rec := serve(h, "GET", "/api/random-123"); rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if rec := serve(h, "DELETE", "/healthz"); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}

	rec := serve(h, "GET", "/metrics")
	if rec.Code != http.StatusOK {
		t.Fatalf("/metrics status = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"http_request_duration_seconds",
		`route="unmatched"`,
		`status="404"`,
		`status="405"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/metrics body missing %s", want)
		}
	}
	if strings.Contains(body, "random-123") {
		t.Error("raw path leaked into labels")
	}
}

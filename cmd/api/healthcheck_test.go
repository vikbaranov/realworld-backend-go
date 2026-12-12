package main

import (
	"database/sql"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func unreachableApp(t *testing.T) *application {
	t.Helper()
	db, err := sql.Open("postgres", "host=127.0.0.1 port=1 user=u password=p dbname=d sslmode=disable connect_timeout=1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	app := &application{db: db, logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	app.registerMetrics(prometheus.NewRegistry())
	return app
}

func TestLivez_OKWithoutDatabase(t *testing.T) {
	rec := httptest.NewRecorder()
	unreachableApp(t).routes().ServeHTTP(rec, httptest.NewRequest("GET", "/livez", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestHealthz_FailsWhenDatabaseDown(t *testing.T) {
	rec := httptest.NewRecorder()
	unreachableApp(t).routes().ServeHTTP(rec, httptest.NewRequest("GET", "/healthz", nil))
	if rec.Code >= 200 && rec.Code < 300 {
		t.Fatalf("status = %d, want non-2xx", rec.Code)
	}
}

func TestLivez_Instrumented(t *testing.T) {
	app := unreachableApp(t)
	app.routes().ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/livez", nil))
	rec := httptest.NewRecorder()
	app.metricsHandler().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	if !strings.Contains(rec.Body.String(), `route="/livez"`) {
		t.Fatalf("no /livez series in metrics:\n%s", rec.Body.String())
	}
}

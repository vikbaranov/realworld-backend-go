package main

import (
	"net/http"
	"strconv"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// unmatchedRoute is the route label for requests that matched no registered template.
const unmatchedRoute = "unmatched"

// registerMetrics creates the request histogram and registers it on reg.
// /metrics serves reg.
func (app *application) registerMetrics(reg *prometheus.Registry) {
	app.registry = reg
	app.httpDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "HTTP request duration in seconds by method, route template and status.",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "route", "status"})
	reg.MustRegister(app.httpDuration)
}

// registerProcessMetrics adds the Go runtime and process collectors to the registry.
func (app *application) registerProcessMetrics() {
	app.registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
}

// handle registers h for method and path, recording metrics and an access log line
// labelled with the path template.
func (app *application) handle(r *httprouter.Router, method, path string, h httprouter.Handle) {
	r.Handle(method, path, app.instrument(path, h))
}

// instrument wraps h so each request is observed in the duration histogram and
// logged with route as the label. The raw path and query are never recorded.
func (app *application) instrument(route string, h httprouter.Handle) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
		if app.httpDuration == nil {
			h(w, r, ps)
			return
		}

		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		h(rec, r, ps)
		elapsed := time.Since(start)

		method := methodLabel(r.Method)
		app.httpDuration.WithLabelValues(method, route, strconv.Itoa(rec.status)).Observe(elapsed.Seconds())
		if app.logger != nil {
			app.logger.Info("request",
				"method", method,
				"route", route,
				"status", rec.status,
				"duration_ms", float64(elapsed.Microseconds())/1000,
				"bytes", rec.bytes,
			)
		}
	}
}

// methodLabel returns m when it is a standard method and "OTHER" otherwise, which
// keeps the method label set bounded for arbitrary client-supplied tokens.
func methodLabel(m string) string {
	switch m {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete,
		http.MethodHead, http.MethodOptions, http.MethodPatch:
		return m
	}
	return "OTHER"
}

// instrumentHTTP adapts instrument to an http.Handler for the router's NotFound
// and MethodNotAllowed hooks.
func (app *application) instrumentHTTP(route string, h http.Handler) http.Handler {
	wrapped := app.instrument(route, func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
		h.ServeHTTP(w, r)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wrapped(w, r, nil)
	})
}

// metricsHandler serves the application registry in the Prometheus text format.
func (app *application) metricsHandler() http.Handler {
	return promhttp.HandlerFor(app.registry, promhttp.HandlerOpts{})
}

// statusRecorder captures the response status and body size.
type statusRecorder struct {
	http.ResponseWriter
	status      int
	bytes       int
	wroteHeader bool
}

func (s *statusRecorder) WriteHeader(code int) {
	if !s.wroteHeader {
		s.status = code
		s.wroteHeader = true
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	s.wroteHeader = true
	n, err := s.ResponseWriter.Write(b)
	s.bytes += n
	return n, err
}

// Unwrap exposes the underlying writer to http.ResponseController.
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

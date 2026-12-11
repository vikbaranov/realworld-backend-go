package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type route struct{ method, path string }

var apiRoutes = []route{
	{"GET", "/user"},
	{"POST", "/users"},
	{"POST", "/users/login"},
	{"PUT", "/user"},
	{"GET", "/profiles/:username"},
	{"POST", "/profiles/:username/follow"},
	{"DELETE", "/profiles/:username/follow"},
	{"GET", "/articles"},
	{"GET", "/articles/:slug"},
	{"GET", "/articles/:slug/comments"},
	{"POST", "/articles"},
	{"POST", "/articles/:slug/comments"},
	{"POST", "/articles/:slug/favorite"},
	{"PUT", "/articles/:slug"},
	{"DELETE", "/articles/:slug"},
	{"DELETE", "/articles/:slug/favorite"},
	{"DELETE", "/articles/:slug/comments/:commentId"},
	{"GET", "/tags"},
}

func TestRouter_APIRoutesUnderPrefix(t *testing.T) {
	r := (&application{}).router()
	for _, rt := range apiRoutes {
		if h, _, _ := r.Lookup(rt.method, "/api"+rt.path); h == nil {
			t.Errorf("%s /api%s not registered", rt.method, rt.path)
		}
	}
}

func TestRouter_UnprefixedRoutesGone(t *testing.T) {
	r := (&application{}).router()
	for _, rt := range []route{{"GET", "/tags"}, {"POST", "/users"}, {"GET", "/articles/x"}} {
		if h, _, _ := r.Lookup(rt.method, rt.path); h != nil {
			t.Errorf("%s %s should not be registered", rt.method, rt.path)
		}
	}
}

func TestRouter_HealthzAtRoot(t *testing.T) {
	r := (&application{}).router()
	if h, _, _ := r.Lookup("GET", "/healthz"); h == nil {
		t.Error("GET /healthz not registered")
	}
	if h, _, _ := r.Lookup("GET", "/api/healthz"); h != nil {
		t.Error("GET /api/healthz should not be registered")
	}
}

func TestRouter_TrailingSlashKeepsPrefix(t *testing.T) {
	h := (&application{}).routes()
	for _, c := range []struct {
		method, path, loc string
		code              int
	}{
		{"GET", "/api/tags/", "/api/tags", http.StatusMovedPermanently},
		{"POST", "/api/users/", "/api/users", http.StatusTemporaryRedirect},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(c.method, c.path, nil))
		if rec.Code != c.code || rec.Header().Get("Location") != c.loc {
			t.Errorf("%s %s: got %d %q, want %d %q", c.method, c.path, rec.Code, rec.Header().Get("Location"), c.code, c.loc)
		}
	}
}

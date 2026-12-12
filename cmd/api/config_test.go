package main

import (
	"strings"
	"testing"
	"time"
)

func envMap(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestSSLFromEnv_DefaultsToVerifyFull(t *testing.T) {
	mode, root, err := sslFromEnv(envMap(nil))
	if err != nil || mode != "verify-full" || root != "/etc/ssl/certs/rds-global-bundle.pem" {
		t.Fatalf("got (%q, %q, %v)", mode, root, err)
	}
}

func TestSSLFromEnv_DisableHasNoRootCert(t *testing.T) {
	mode, root, err := sslFromEnv(envMap(map[string]string{"POSTGRES_SSLMODE": "disable"}))
	if err != nil || mode != "disable" || root != "" {
		t.Fatalf("got (%q, %q, %v)", mode, root, err)
	}
}

func TestSSLFromEnv_CustomRootCert(t *testing.T) {
	mode, root, err := sslFromEnv(envMap(map[string]string{
		"POSTGRES_SSLMODE": "verify-ca", "POSTGRES_SSLROOTCERT": "/x.pem",
	}))
	if err != nil || mode != "verify-ca" || root != "/x.pem" {
		t.Fatalf("got (%q, %q, %v)", mode, root, err)
	}
}

func TestSSLFromEnv_RejectsUnsupported(t *testing.T) {
	for _, m := range []string{"prefer", "allow", "VERIFY-FULL"} {
		if _, _, err := sslFromEnv(envMap(map[string]string{"POSTGRES_SSLMODE": m})); err == nil {
			t.Errorf("%q: expected error", m)
		}
	}
}

func TestPostgresDSN_QuotesValues(t *testing.T) {
	dsn := postgresConfig{Host: "h", Port: 5432, User: "u", Password: `p'a ss\w`, DBName: "d", SSLMode: "disable"}.dsn()
	if !strings.Contains(dsn, `password='p\'a ss\\w'`) {
		t.Fatalf("dsn = %s", dsn)
	}
}

func TestPostgresDSN_RootCertOnlyWhenSet(t *testing.T) {
	c := postgresConfig{Host: "h", Port: 5432, User: "u", Password: "p", DBName: "d", SSLMode: "verify-full"}
	if strings.Contains(c.dsn(), "sslrootcert") {
		t.Error("unexpected sslrootcert")
	}
	c.SSLRootCert = "/x.pem"
	if !strings.Contains(c.dsn(), "sslrootcert='/x.pem'") {
		t.Errorf("dsn = %s", c.dsn())
	}
}

func TestPoolFromEnv_Defaults(t *testing.T) {
	p, err := poolFromEnv(envMap(nil))
	if err != nil || p.MaxOpenConns != 10 || p.MaxIdleConns != 5 || p.ConnMaxLifetime != 30*time.Minute {
		t.Fatalf("got (%+v, %v)", p, err)
	}
}

func TestPoolFromEnv_Custom(t *testing.T) {
	p, err := poolFromEnv(envMap(map[string]string{
		"DB_MAX_OPEN_CONNS": "20", "DB_MAX_IDLE_CONNS": "2", "DB_CONN_MAX_LIFETIME": "1h",
	}))
	if err != nil || p.MaxOpenConns != 20 || p.MaxIdleConns != 2 || p.ConnMaxLifetime != time.Hour {
		t.Fatalf("got (%+v, %v)", p, err)
	}
}

func TestPoolFromEnv_RejectsInvalid(t *testing.T) {
	for name, env := range map[string]map[string]string{
		"open not a number":     {"DB_MAX_OPEN_CONNS": "abc"},
		"idle not a number":     {"DB_MAX_IDLE_CONNS": "abc"},
		"lifetime not duration": {"DB_CONN_MAX_LIFETIME": "abc"},
		"idle above open":       {"DB_MAX_OPEN_CONNS": "10", "DB_MAX_IDLE_CONNS": "20"},
	} {
		if _, err := poolFromEnv(envMap(env)); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

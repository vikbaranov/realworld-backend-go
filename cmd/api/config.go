package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const defaultSSLRootCert = "/etc/ssl/certs/rds-global-bundle.pem"

type postgresConfig struct {
	Host        string
	Port        int
	User        string
	Password    string
	DBName      string
	SSLMode     string
	SSLRootCert string
}

// dsn builds a lib/pq key=value connection string with every value quoted.
func (c postgresConfig) dsn() string {
	quote := func(v string) string {
		v = strings.ReplaceAll(v, `\`, `\\`)
		v = strings.ReplaceAll(v, `'`, `\'`)
		return "'" + v + "'"
	}
	parts := []string{
		"host=" + quote(c.Host),
		fmt.Sprintf("port=%d", c.Port),
		"user=" + quote(c.User),
		"password=" + quote(c.Password),
		"dbname=" + quote(c.DBName),
		"sslmode=" + quote(c.SSLMode),
	}
	if c.SSLRootCert != "" {
		parts = append(parts, "sslrootcert="+quote(c.SSLRootCert))
	}
	return strings.Join(parts, " ")
}

// sslFromEnv reads POSTGRES_SSLMODE (default verify-full) and
// POSTGRES_SSLROOTCERT. Only the modes lib/pq supports are accepted.
func sslFromEnv(getenv func(string) string) (mode, rootCert string, err error) {
	mode = getenv("POSTGRES_SSLMODE")
	if mode == "" {
		mode = "verify-full"
	}
	switch mode {
	case "disable", "require":
		return mode, "", nil
	case "verify-ca", "verify-full":
		rootCert = getenv("POSTGRES_SSLROOTCERT")
		if rootCert == "" {
			rootCert = defaultSSLRootCert
		}
		return mode, rootCert, nil
	default:
		return "", "", fmt.Errorf("unsupported POSTGRES_SSLMODE %q: want disable, require, verify-ca or verify-full", mode)
	}
}

type poolConfig struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// poolFromEnv reads DB_MAX_OPEN_CONNS (default 10), DB_MAX_IDLE_CONNS (default 5)
// and DB_CONN_MAX_LIFETIME (default 30m, a time.ParseDuration value).
func poolFromEnv(getenv func(string) string) (poolConfig, error) {
	p := poolConfig{MaxOpenConns: 10, MaxIdleConns: 5, ConnMaxLifetime: 30 * time.Minute}

	for _, f := range []struct {
		name string
		dst  *int
	}{
		{"DB_MAX_OPEN_CONNS", &p.MaxOpenConns},
		{"DB_MAX_IDLE_CONNS", &p.MaxIdleConns},
	} {
		v := getenv(f.name)
		if v == "" {
			continue
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return poolConfig{}, fmt.Errorf("%s must be a non-negative integer, got %q", f.name, v)
		}
		*f.dst = n
	}

	if v := getenv("DB_CONN_MAX_LIFETIME"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return poolConfig{}, fmt.Errorf("DB_CONN_MAX_LIFETIME: %w", err)
		}
		p.ConnMaxLifetime = d
	}

	if p.MaxIdleConns > p.MaxOpenConns {
		return poolConfig{}, fmt.Errorf("DB_MAX_IDLE_CONNS (%d) must not exceed DB_MAX_OPEN_CONNS (%d)", p.MaxIdleConns, p.MaxOpenConns)
	}
	return p, nil
}

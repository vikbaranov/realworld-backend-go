package main

import (
	"fmt"
	"strings"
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

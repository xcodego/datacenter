package app

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
)

// TLSSettings is optional TLS for any engine datasource.
type TLSSettings struct {
	Enabled            bool   `yaml:"enabled"`
	InsecureSkipVerify bool   `yaml:"insecure_skip_verify"`
	CAFile             string `yaml:"ca_file"`
	CertFile           string `yaml:"cert_file"`
	KeyFile            string `yaml:"key_file"`
	ServerName         string `yaml:"server_name"`
}

// TLSEnabled reports whether TLS should be used for this datasource.
func (d DataSource) TLSEnabled() bool {
	return d.TLS.Enabled
}

// BuildTLSConfig returns a *tls.Config when TLS is enabled; otherwise (nil, nil).
func (d DataSource) BuildTLSConfig() (*tls.Config, error) {
	if !d.TLS.Enabled {
		return nil, nil
	}
	cfg := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: d.TLS.InsecureSkipVerify,
	}
	if d.TLS.ServerName != "" {
		cfg.ServerName = d.TLS.ServerName
	}
	if d.TLS.CAFile != "" {
		pem, err := os.ReadFile(d.TLS.CAFile)
		if err != nil {
			return nil, fmt.Errorf("tls ca_file: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("tls ca_file: no certificates found in %s", d.TLS.CAFile)
		}
		cfg.RootCAs = pool
	}
	if d.TLS.CertFile != "" || d.TLS.KeyFile != "" {
		if d.TLS.CertFile == "" || d.TLS.KeyFile == "" {
			return nil, fmt.Errorf("tls cert_file and key_file must both be set for mTLS")
		}
		cert, err := tls.LoadX509KeyPair(d.TLS.CertFile, d.TLS.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("tls client cert: %w", err)
		}
		cfg.Certificates = []tls.Certificate{cert}
	}
	return cfg, nil
}

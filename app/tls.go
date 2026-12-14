package app

import (
	"crypto/tls"
)

// TLSEnabled reports whether TLS should be used for this datasource.
func (d DataSource) TLSEnabled() bool {
	return d.TLS
}

// BuildTLSConfig returns a *tls.Config when TLS is enabled; otherwise (nil, nil).
func (d DataSource) BuildTLSConfig() (*tls.Config, error) {
	if !d.TLS {
		return nil, nil
	}
	return &tls.Config{MinVersion: tls.VersionTLS12}, nil
}

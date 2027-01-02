package network

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
)

// TLSOptions configures TLS certificate loading and verification.
type TLSOptions struct {
	CertFile           string
	KeyFile            string
	CAFile             string
	ServerName         string
	MinVersion         uint16
	InsecureSkipVerify bool
	ReloadOnHandshake  bool
}

// LoadTLSConfig loads TLS configuration from certificate files.
// Returns nil if no cert/key files are provided (non-TLS mode).
func LoadTLSConfig(certFile, keyFile, caFile string) (*tls.Config, error) {
	return LoadTLSConfigWithOptions(TLSOptions{
		CertFile: certFile,
		KeyFile:  keyFile,
		CAFile:   caFile,
	})
}

// LoadTLSConfigWithOptions loads TLS configuration from TLSOptions.
// Returns nil if no cert, key, or CA file is provided.
func LoadTLSConfigWithOptions(opts TLSOptions) (*tls.Config, error) {
	if opts.CertFile == "" && opts.CAFile == "" {
		return nil, nil
	}

	minVer := opts.MinVersion
	if minVer == 0 {
		minVer = tls.VersionTLS12
	}
	cfg := &tls.Config{
		MinVersion:         minVer,
		ServerName:         opts.ServerName,
		InsecureSkipVerify: opts.InsecureSkipVerify,
	}

	if opts.CertFile != "" {
		cert, err := tls.LoadX509KeyPair(opts.CertFile, opts.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("failed to load certificate/key pair: %w", err)
		}
		cfg.Certificates = []tls.Certificate{cert}
		if opts.ReloadOnHandshake {
			certFile, keyFile := opts.CertFile, opts.KeyFile
			cfg.GetCertificate = func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
				c, err := tls.LoadX509KeyPair(certFile, keyFile)
				if err != nil {
					return nil, err
				}
				return &c, nil
			}
		}
	}

	if opts.CAFile != "" {
		caCertData, err := os.ReadFile(opts.CAFile)
		if err != nil {
			return nil, fmt.Errorf("failed to read CA certificate file: %w", err)
		}
		caCertPool := x509.NewCertPool()
		if !caCertPool.AppendCertsFromPEM(caCertData) {
			return nil, fmt.Errorf("failed to parse CA certificate from %s", opts.CAFile)
		}
		cfg.RootCAs = caCertPool
		if opts.CertFile != "" {
			cfg.ClientCAs = caCertPool
			cfg.ClientAuth = tls.RequireAndVerifyClientCert
		}
	}

	return cfg, nil
}

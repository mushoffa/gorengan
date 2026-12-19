package server

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"time"
)

type config struct {
	appName        string
	readTimeout    time.Duration
	writeTimeout   time.Duration
	idleTimeout    time.Duration
	bodyLimit      int
	recover        bool
	requestID      bool
	accessLog      bool
	startupMessage bool
	certFile       string
	keyFile        string
	clientCAFile   string
	tlsConfig      *tls.Config
	tlsMinVersion  uint16
}

type Options []Option

// Option configures a web server.
type Option func(*config)

func newConfig(opts Options) config {
	cfg := config{
		readTimeout:  15 * time.Second,
		writeTimeout: 15 * time.Second,
		idleTimeout:  60 * time.Second,
		bodyLimit:    4 * 1024 * 1024, // 4 MB
		recover:      true,
	}
	for _, opt := range opts {
		opt(&cfg)
	}
	return cfg
}

// WithAppName sets the application name (shown in Fiber's startup banner).
func WithAppName(name string) Option { return func(c *config) { c.appName = name } }

func WithReadTimeout(d time.Duration) Option  { return func(c *config) { c.readTimeout = d } }
func WithWriteTimeout(d time.Duration) Option { return func(c *config) { c.writeTimeout = d } }
func WithIdleTimeout(d time.Duration) Option  { return func(c *config) { c.idleTimeout = d } }

// WithBodyLimit sets the maximum request body size in bytes.
// Zero keeps the default value (4 MB on both).
func WithBodyLimit(bytes int) Option { return func(c *config) { c.bodyLimit = bytes } }

// WithRecover enables or disables turning handler panics into 500 response.
// Default: true
func WithRecover(on bool) Option { return func(c *config) { c.recover = on } }

// WithRequestID sets an X-Request-ID header on every request and response.
func WithRequestID() Option { return func(c *config) { c.requestID = true } }

// WithAccessLog logs every request.
func WithAccessLog() Option { return func(c *config) { c.accessLog = true } }

// WithStartupMessage shows Fiber's startup banner (hidden by default).
func WithStartupMessage() Option { return func(c *config) { c.startupMessage = true } }

// WithTLS serves HTTPS using a PEM certificate and private key file.
func WithTLS(certFile, keyFile string) Option {
	return func(c *config) { c.certFile, c.keyFile = certFile, keyFile }
}

// WithMutualTLS requires every client to present a certificate signed by one
// of the CAs in clientCAFile (PEM). It must be combined with WithTLS.
func WithMutualTLS(clientCAFile string) Option {
	return func(c *config) { c.clientCAFile = clientCAFile }
}

// WithTLSMinVersion sets the minimum TLS version for WithTLS. The Fiber
// backend accepts only tls.VersionTLS12 (default) and tls.VersionTLS13.
func WithTLSMinVersion(v uint16) Option {
	return func(c *config) { c.tlsMinVersion = v }
}

// WithTLSConfig serves HTTPS with a fully custom *tls.Config (for example one
// that gets certificates from an external provider). It replaces WithTLS,
// WithMutualTLS and WithTLSMinVersion.
func WithTLSConfig(cfg *tls.Config) Option {
	return func(c *config) { c.tlsConfig = cfg }
}

// tlsFromFiles builds a *tls.Config from the WithTLS / WithMutualTLS files.
// net/http's ListenAndServeTLS loads the key pair itself (loadCert=false);
// WebServer that wrap a plain listener need it loaded here (loadCert=true).
func (c config) tlsFromFiles(loadCert bool) (*tls.Config, error) {
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12}
	if c.tlsMinVersion != 0 {
		tlsConfig.MinVersion = c.tlsMinVersion
	}
	if loadCert {
		cert, err := tls.LoadX509KeyPair(c.certFile, c.keyFile)
		if err != nil {
			return nil, fmt.Errorf("server: load certificate: %w", err)
		}
		tlsConfig.Certificates = []tls.Certificate{cert}
	}
	if c.clientCAFile != "" {
		pem, err := os.ReadFile(c.clientCAFile)
		if err != nil {
			return nil, fmt.Errorf("server: read client CA: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("server: no valid PEM certificate in %q", c.clientCAFile)
		}
		tlsConfig.ClientCAs = pool
		tlsConfig.ClientAuth = tls.RequireAndVerifyClientCert
	}
	return tlsConfig, nil
}

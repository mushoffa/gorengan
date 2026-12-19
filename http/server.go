package http

import (
	"github.com/mushoffa/gorengan/http/server"
)

type (
	Context      = server.Context
	Handler      = server.Handler
	Middleware   = server.Middleware
	Router       = server.Router
	Error        = server.Error
	ServerOption = server.Option
)

// WebServer options.
var (
	WithAppName        = server.WithAppName
	WithReadTimeout    = server.WithReadTimeout
	WithWriteTimeout   = server.WithWriteTimeout
	WithIdleTimeout    = server.WithIdleTimeout
	WithBodyLimit      = server.WithBodyLimit
	WithRecover        = server.WithRecover
	WithRequestID      = server.WithRequestID
	WithAccessLog      = server.WithAccessLog
	WithStartupMessage = server.WithStartupMessage
	WithTLS            = server.WithTLS
	WithMutualTLS      = server.WithMutualTLS
	WithTLSMinVersion  = server.WithTLSMinVersion
	WithTLSConfig      = server.WithTLSConfig
)

func Server(opts ...server.Option) server.Factory {
	return server.New(opts...)
}

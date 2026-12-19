package server

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"

	fiberv3 "github.com/gofiber/fiber/v3"
	loggerv3 "github.com/gofiber/fiber/v3/middleware/logger"
	recoverv3 "github.com/gofiber/fiber/v3/middleware/recover"
	requestidv3 "github.com/gofiber/fiber/v3/middleware/requestid"
)

var _ WebServer = (*fiberV3)(nil)

type fiberV3 struct {
	*fiberV3Router
	server *fiberv3.App
	cfg    config
}

// NewFiberV3 returns a WebServer backed by Fiber v3.
func NewFiberV3(opts ...Option) WebServer {
	cfg := newConfig(opts)
	app := fiberv3.New(fiberv3.Config{
		AppName:      cfg.appName,
		ReadTimeout:  cfg.readTimeout,
		WriteTimeout: cfg.writeTimeout,
		IdleTimeout:  cfg.idleTimeout,
		BodyLimit:    cfg.bodyLimit, // 0 keeps Fiber's default
		// ErrorHandler: fiberV3ErrorHandler,
	})

	if cfg.recover {
		app.Use(recoverv3.New())
	}
	if cfg.requestID {
		app.Use(requestidv3.New())
	}
	if cfg.accessLog {
		app.Use(loggerv3.New())
	}

	return &fiberV3{fiberV3Router: &fiberV3Router{router: app}, server: app, cfg: cfg}
}

func (s *fiberV3) Start(addr string) error {
	listenCfg := fiberv3.ListenConfig{DisableStartupMessage: !s.cfg.startupMessage}

	switch {
	case s.cfg.tlsConfig != nil:
		listenCfg.TLSConfig = s.cfg.tlsConfig
	case s.cfg.certFile != "" || s.cfg.keyFile != "":
		if v := s.cfg.tlsMinVersion; v != 0 && v != tls.VersionTLS12 && v != tls.VersionTLS13 {
			// Fiber panics on other values; return an error instead.
			return fmt.Errorf("server: Fiber backend supports only TLS 1.2 and 1.3 as minimum version, got %#x", v)
		}
		listenCfg.CertFile = s.cfg.certFile
		listenCfg.CertKeyFile = s.cfg.keyFile
		listenCfg.CertClientFile = s.cfg.clientCAFile
		listenCfg.TLSMinVersion = s.cfg.tlsMinVersion
	case s.cfg.clientCAFile != "":
		// Fiber would ignore the CA file and serve plaintext; refuse instead.
		return errMutualNeedsTLS
	}
	return s.server.Listen(addr, listenCfg)
}

func (s *fiberV3) Shutdown(ctx context.Context) error {
	return s.server.ShutdownWithContext(ctx)
}

// fiberV3Context implements Context by delegating to fiberv3.Ctx.
type fiberV3Context struct {
	ctx fiberv3.Ctx
}

func (x *fiberV3Context) Context() context.Context   { return x.ctx.Context() }
func (x *fiberV3Context) Method() string             { return x.ctx.Method() }
func (x *fiberV3Context) Path() string               { return x.ctx.Path() }
func (x *fiberV3Context) Param(key string) string    { return x.ctx.Params(key) }
func (x *fiberV3Context) Query(key string) string    { return x.ctx.Query(key) }
func (x *fiberV3Context) Header(key string) string   { return x.ctx.Get(key) }
func (x *fiberV3Context) SetHeader(key, val string)  { x.ctx.Set(key, val) }
func (x *fiberV3Context) Body() []byte               { return x.ctx.Body() }
func (x *fiberV3Context) BindJSON(v any) error       { return json.Unmarshal(x.ctx.Body(), v) }
func (x *fiberV3Context) JSON(v any) error           { return x.ctx.JSON(v) }
func (x *fiberV3Context) String(s string) error      { return x.ctx.SendString(s) }
func (x *fiberV3Context) NoContent() error           { return x.ctx.SendStatus(fiberv3.StatusNoContent) }
func (x *fiberV3Context) Locals(k any, v ...any) any { return x.ctx.Locals(k, v...) }

func (x *fiberV3Context) Status(code int) Context {
	x.ctx.Status(code)
	return x
}

func fiberV3Handler(h Handler) fiberv3.Handler {
	return func(ctx fiberv3.Ctx) error { return h(&fiberV3Context{ctx: ctx}) }
}

func fiberV3Use(mw Middleware) fiberv3.Handler {
	return func(ctx fiberv3.Ctx) error {
		next := func(Context) error { return ctx.Next() }
		return mw(next)(&fiberV3Context{ctx: ctx})
	}
}

// fiberV3Router implements Router on top of fiberv3.Router (app or group).
type fiberV3Router struct {
	router fiberv3.Router
}

func (r *fiberV3Router) handle(method, path string, h Handler, mw []Middleware) Router {
	r.router.Add([]string{method}, path, fiberV3Handler(chain(h, mw)))
	return r
}

func (r *fiberV3Router) Get(p string, h Handler, mw ...Middleware) Router {
	return r.handle(fiberv3.MethodGet, p, h, mw)
}
func (r *fiberV3Router) Post(p string, h Handler, mw ...Middleware) Router {
	return r.handle(fiberv3.MethodPost, p, h, mw)
}
func (r *fiberV3Router) Put(p string, h Handler, mw ...Middleware) Router {
	return r.handle(fiberv3.MethodPut, p, h, mw)
}
func (r *fiberV3Router) Patch(p string, h Handler, mw ...Middleware) Router {
	return r.handle(fiberv3.MethodPatch, p, h, mw)
}
func (r *fiberV3Router) Delete(p string, h Handler, mw ...Middleware) Router {
	return r.handle(fiberv3.MethodDelete, p, h, mw)
}

func (r *fiberV3Router) Use(mw ...Middleware) Router {
	for _, m := range mw {
		r.router.Use(fiberV3Use(m))
	}
	return r
}

func (r *fiberV3Router) Group(prefix string, mw ...Middleware) Router {
	g := &fiberV3Router{router: r.router.Group(prefix)}
	g.Use(mw...)
	return g
}

// fiberV3ErrorHandler maps facade and Fiber errors to a JSON error response.
/*
func fiberV3ErrorHandler(c fiberv3.Ctx, err error) error {
	code := fiberv3.StatusInternalServerError
	msg := err.Error()

	var handlerError *Error
	var fiberError *fiberv3.Error
	switch {
	case errors.As(err, &handlerError):
		code, msg = handlerError.Code, handlerError.Message
	case errors.As(err, &fiberError):
		code, msg = fiberError.Code, fiberError.Message
	}
	return c.Status(code).JSON(map[string]string{"error": msg})
}
*/

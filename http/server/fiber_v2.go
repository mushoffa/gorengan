package server

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"net"

	fiberv2 "github.com/gofiber/fiber/v2"
	loggerv2 "github.com/gofiber/fiber/v2/middleware/logger"
	recoverv2 "github.com/gofiber/fiber/v2/middleware/recover"
	requestidv2 "github.com/gofiber/fiber/v2/middleware/requestid"
)

var _ WebServer = (*fiberV2)(nil)

type fiberV2 struct {
	*fiberV2Router
	server *fiberv2.App
	cfg    config
}

// NewFiberV2 returns a WebServer backed by Fiber v2.
//
// TLS is served through a plain listener wrapped with crypto/tls, so
// WithTLSMinVersion accepts any version here (Fiber v2 has no such setting).
func NewFiberV2(opts ...Option) WebServer {
	cfg := newConfig(opts)

	app := fiberv2.New(fiberv2.Config{
		AppName:      cfg.appName,
		ReadTimeout:  cfg.readTimeout,
		WriteTimeout: cfg.writeTimeout,
		IdleTimeout:  cfg.idleTimeout,
		BodyLimit:    cfg.bodyLimit, // 0 keeps Fiber's default
		// ErrorHandler:          fiberV2ErrorHandler,
		DisableStartupMessage: !cfg.startupMessage,
	})

	if cfg.recover {
		app.Use(recoverv2.New())
	}
	if cfg.requestID {
		app.Use(requestidv2.New())
	}
	if cfg.accessLog {
		app.Use(loggerv2.New())
	}

	return &fiberV2{fiberV2Router: &fiberV2Router{router: app}, server: app, cfg: cfg}
}

func (s *fiberV2) Start(addr string) error {
	var tc *tls.Config
	switch {
	case s.cfg.tlsConfig != nil:
		tc = s.cfg.tlsConfig.Clone()
	case s.cfg.certFile != "" || s.cfg.keyFile != "":
		var err error
		if tc, err = s.cfg.tlsFromFiles(true); err != nil {
			return err
		}
	case s.cfg.clientCAFile != "":
		// Fiber would ignore the CA file and serve plaintext; refuse instead.
		return errMutualNeedsTLS
	}

	if tc == nil {
		return s.server.Listen(addr)
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	return s.server.Listener(tls.NewListener(listener, tc))
}

func (s *fiberV2) Shutdown(ctx context.Context) error {
	return s.server.ShutdownWithContext(ctx)
}

// fiberV2Context implements Context by delegating to *fiberv2.Ctx.
type fiberV2Context struct {
	ctx *fiberv2.Ctx
}

func (x *fiberV2Context) Context() context.Context   { return x.ctx.UserContext() }
func (x *fiberV2Context) Method() string             { return x.ctx.Method() }
func (x *fiberV2Context) Path() string               { return x.ctx.Path() }
func (x *fiberV2Context) Param(key string) string    { return x.ctx.Params(key) }
func (x *fiberV2Context) Query(key string) string    { return x.ctx.Query(key) }
func (x *fiberV2Context) Header(key string) string   { return x.ctx.Get(key) }
func (x *fiberV2Context) SetHeader(key, val string)  { x.ctx.Set(key, val) }
func (x *fiberV2Context) Body() []byte               { return x.ctx.Body() }
func (x *fiberV2Context) BindJSON(v any) error       { return json.Unmarshal(x.ctx.Body(), v) }
func (x *fiberV2Context) JSON(v any) error           { return x.ctx.JSON(v) }
func (x *fiberV2Context) String(s string) error      { return x.ctx.SendString(s) }
func (x *fiberV2Context) NoContent() error           { return x.ctx.SendStatus(fiberv2.StatusNoContent) }
func (x *fiberV2Context) Locals(k any, v ...any) any { return x.ctx.Locals(k, v...) }

func (x *fiberV2Context) Status(code int) Context {
	x.ctx.Status(code)
	return x
}

func fiberV2Handler(h Handler) fiberv2.Handler {
	return func(ctx *fiberv2.Ctx) error { return h(&fiberV2Context{ctx: ctx}) }
}

// fiberV2Use turns a Middleware into a Fiber middleware whose "next" is ctx.Next().
func fiberV2Use(mw Middleware) fiberv2.Handler {
	return func(ctx *fiberv2.Ctx) error {
		next := func(Context) error { return ctx.Next() }
		return mw(next)(&fiberV2Context{ctx: ctx})
	}
}

// fiberV2Router implements Router on top of fiberv2.Router (app or group).
type fiberV2Router struct {
	router fiberv2.Router
}

func (r *fiberV2Router) handle(method, path string, h Handler, mw []Middleware) Router {
	r.router.Add(method, path, fiberV2Handler(chain(h, mw)))
	return r
}

func (r *fiberV2Router) Get(p string, h Handler, mw ...Middleware) Router {
	return r.handle(fiberv2.MethodGet, p, h, mw)
}
func (r *fiberV2Router) Post(p string, h Handler, mw ...Middleware) Router {
	return r.handle(fiberv2.MethodPost, p, h, mw)
}
func (r *fiberV2Router) Put(p string, h Handler, mw ...Middleware) Router {
	return r.handle(fiberv2.MethodPut, p, h, mw)
}
func (r *fiberV2Router) Patch(p string, h Handler, mw ...Middleware) Router {
	return r.handle(fiberv2.MethodPatch, p, h, mw)
}
func (r *fiberV2Router) Delete(p string, h Handler, mw ...Middleware) Router {
	return r.handle(fiberv2.MethodDelete, p, h, mw)
}

func (r *fiberV2Router) Use(mw ...Middleware) Router {
	for _, m := range mw {
		r.router.Use(fiberV2Use(m))
	}
	return r
}

func (r *fiberV2Router) Group(prefix string, mw ...Middleware) Router {
	g := &fiberV2Router{router: r.router.Group(prefix)}
	g.Use(mw...)
	return g
}

// fiberV2ErrorHandler maps facade and Fiber errors to a JSON error response.
/*
func fiberV2ErrorHandler(ctx *fiberv2.Ctx, err error) error {
	code := fiberv2.StatusInternalServerError
	msg := err.Error()

	var handlerError *Error
	var fiberError *fiberv3.Error
	switch {
	case errors.As(err, &handlerError):
		code, msg = handlerError.Code, handlerError.Message
	case errors.As(err, &fiberError):
		code, msg = fiberError.Code, fiberError.Message
	}
	return ctx.Status(code).JSON(map[string]string{"error": msg})
}
*/

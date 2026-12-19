package server

import (
	"context"
)

// Handler handles a single HTTP request.
type Handler func(Context) error

// Middleware wraps a Handler. Call next to continue the chain.
type Middleware func(next Handler) Handler

type Context interface {
	// Context returns the request-scoped context.Context.
	Context() context.Context
	Method() string
	Path() string
	// Param returns a route parameter, e.g. "id" for "/users/:id".
	Param(key string) string
	Query(key string) string
	Header(key string) string
	SetHeader(key, value string)
	Body() []byte
	// BindJSON decodes the request body into v.
	BindJSON(v any) error
	// Status sets the response status code and returns c for chaining.
	Status(code int) Context
	JSON(v any) error
	String(s string) error
	NoContent() error
	// Locals gets or sets a value scoped to the current request.
	Locals(key any, value ...any) any
}

// Router registers routes. WebServer(s) and route groups implement it.
type Router interface {
	// Use registers middleware for the routes registered after this call.
	Use(mw ...Middleware) Router

	Get(path string, h Handler, mw ...Middleware) Router
	Post(path string, h Handler, mw ...Middleware) Router
	Put(path string, h Handler, mw ...Middleware) Router
	Patch(path string, h Handler, mw ...Middleware) Router
	Delete(path string, h Handler, mw ...Middleware) Router

	// Group creates a sub-router with a path prefix and optional middleware.
	Group(prefix string, mw ...Middleware) Router
}

// WebServer is an Http server.
type WebServer interface {
	Router
	Start(address string) error
	Shutdown(ctx context.Context) error
}

// chain wraps h so mw[0] runs first.
func chain(h Handler, mw []Middleware) Handler {
	for i := len(mw) - 1; i >= 0; i-- {
		h = mw[i](h)
	}
	return h
}

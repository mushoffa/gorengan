package server

var _ Factory = (*factory)(nil)

type Factory interface {
	// WebServer
	Fiber() FiberFactory
}

type factory struct {
	// WebServer
	opts Options
}

func New(opts ...Option) Factory {
	return &factory{
		opts: opts,
	}
}

func (s *factory) Fiber() FiberFactory {
	return NewFiber(s.opts...)
}

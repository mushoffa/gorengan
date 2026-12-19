package server

var _ FiberFactory = (*fiber)(nil)

type FiberFactory interface {
	V2() WebServer
	V3() WebServer
}

type fiber struct {
	opts Options
}

func NewFiber(opts ...Option) FiberFactory {
	return &fiber{opts: opts}
}

func (s *fiber) V2() WebServer {
	return NewFiberV2(s.opts...)
}

func (s *fiber) V3() WebServer {
	return NewFiberV3(s.opts...)
}

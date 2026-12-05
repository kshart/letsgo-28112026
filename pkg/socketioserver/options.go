package socketioserver

import "time"

// Option -.
type Option func(*Server)

// ShutdownTimeout -.
func ShutdownTimeout(shutdownTimeout time.Duration) Option {
	return func(s *Server) {
		s.shutdownTimeout = shutdownTimeout
	}
}

// Addr -.
func Addr(addr string) Option {
	return func(s *Server) {
		s.addr = addr
	}
}

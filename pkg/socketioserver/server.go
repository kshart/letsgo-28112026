// Package socketioserver implements SocketIO server.
package socketioserver

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/kshart/letsgo-28112026/pkg/logger"
	"github.com/zishang520/socket.io/servers/socket/v3"
	"github.com/zishang520/socket.io/v3/pkg/types"

	"golang.org/x/sync/errgroup"
)

const (
	_defaultAddr            = ":2222"
	_defaultShutdownTimeout = 3 * time.Second
)

// Server -.
type Server struct {
	ctx context.Context
	eg  *errgroup.Group

	io              *socket.Server
	httpServer      *http.Server
	notify          chan error
	addr            string
	shutdownTimeout time.Duration

	logger logger.Interface
}

// New -.
func New(l logger.Interface, optsCustom ...Option) *Server {
	group, ctx := errgroup.WithContext(context.Background())
	group.SetLimit(1)

	s := &Server{
		ctx:             ctx,
		eg:              group,
		io:              nil,
		notify:          make(chan error, 1),
		addr:            _defaultAddr,
		shutdownTimeout: _defaultShutdownTimeout,
		logger:          l,
	}

	// Custom options
	for _, opt := range optsCustom {
		opt(s)
	}

	opts := socket.DefaultServerOptions()
	opts.SetCors(&types.Cors{Origin: "*"})

	io := socket.NewServer(nil, opts)
	s.io = io

	mux := http.NewServeMux()
	mux.Handle("/socket.io/", io.ServeHandler(nil))
	// mux.HandleFunc("/some/", func(w http.ResponseWriter, r *http.Request) {
	// 	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	// 	w.WriteHeader(http.StatusOK)
	// 	fmt.Fprintln(w, "Здарова")
	// })

	s.httpServer = &http.Server{
		Addr:    s.addr,
		Handler: mux,
	}

	return s
}

// IO -.
func (s *Server) IO() *socket.Server {
	return s.io
}

// Start -.
func (s *Server) Start() {
	s.eg.Go(func() error {
		err := s.httpServer.ListenAndServe()

		if err != nil {
			s.notify <- err
			close(s.notify)

			return err
		}

		return nil
	})

	s.logger.Info("socketio server - Server - Started")
}

// Notify -.
func (s *Server) Notify() <-chan error {
	return s.notify
}

// Shutdown -.
func (s *Server) Shutdown() error {
	var shutdownErrors []error

	ctx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
	defer cancel()

	ioClosed := make(chan error, 1)
	s.io.Close(func(err error) {
		ioClosed <- err
	})

	select {
	case err := <-ioClosed:
		shutdownErrors = append(shutdownErrors, err)
	case <-ctx.Done():
	}

	err := s.httpServer.Shutdown(ctx)
	shutdownErrors = append(shutdownErrors, err)

	err = s.eg.Wait()
	if err != nil && !errors.Is(err, context.Canceled) {
		s.logger.Error(err, "socketio server - Server - Shutdown - s.eg.Wait")
		shutdownErrors = append(shutdownErrors, err)
	}

	s.logger.Info("socketio server - Server - Shutdown")

	return errors.Join(shutdownErrors...)
}

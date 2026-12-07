// Package app configures and runs application.
package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/kshart/letsgo-28112026/config"
	amqprpc "github.com/kshart/letsgo-28112026/internal/controller/amqp_rpc"
	"github.com/kshart/letsgo-28112026/internal/controller/grpc"
	grpcmw "github.com/kshart/letsgo-28112026/internal/controller/grpc/middleware"
	natsrpc "github.com/kshart/letsgo-28112026/internal/controller/nats_rpc"
	"github.com/kshart/letsgo-28112026/internal/controller/restapi"
	"github.com/kshart/letsgo-28112026/internal/controller/socketio"
	persistNoteRepo "github.com/kshart/letsgo-28112026/internal/repo/persistent/note"
	persistTranslationRepo "github.com/kshart/letsgo-28112026/internal/repo/persistent/translation"
	persistUserRepo "github.com/kshart/letsgo-28112026/internal/repo/persistent/user"
	"github.com/kshart/letsgo-28112026/internal/repo/webapi"
	"github.com/kshart/letsgo-28112026/internal/usecase"
	"github.com/kshart/letsgo-28112026/internal/usecase/eventSender"
	"github.com/kshart/letsgo-28112026/internal/usecase/note"
	"github.com/kshart/letsgo-28112026/internal/usecase/translation"
	"github.com/kshart/letsgo-28112026/internal/usecase/user"
	"github.com/kshart/letsgo-28112026/pkg/grpcserver"
	"github.com/kshart/letsgo-28112026/pkg/httpserver"
	"github.com/kshart/letsgo-28112026/pkg/jwt"
	"github.com/kshart/letsgo-28112026/pkg/logger"
	natsRPCServer "github.com/kshart/letsgo-28112026/pkg/nats/nats_rpc/server"
	"github.com/kshart/letsgo-28112026/pkg/postgres"
	rmqRPCServer "github.com/kshart/letsgo-28112026/pkg/rabbitmq/rmq_rpc/server"
	"github.com/kshart/letsgo-28112026/pkg/socketioserver"
	"github.com/kshart/letsgo-28112026/pkg/tracing"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	pbgrpc "google.golang.org/grpc"
)

type useCases struct {
	translation usecase.Translation
	user        usecase.User
	note        usecase.Note
	eventSender usecase.EventSender
}

type servers struct {
	rmq      *rmqRPCServer.Server
	nats     *natsRPCServer.Server
	grpc     *grpcserver.Server
	http     *httpserver.Server
	socketio *socketioserver.Server
}

func initUseCases(pg *postgres.Postgres, jwtManager *jwt.Manager) useCases {
	translationRepo := persistTranslationRepo.New(pg)
	userRepo := persistUserRepo.New(pg)
	noteRepo := persistNoteRepo.New(pg)

	eventSenderUseCase := eventSender.New()

	return useCases{
		user:        user.New(userRepo, jwtManager),
		translation: translation.New(translationRepo, webapi.New()),
		note:        note.New(noteRepo, eventSenderUseCase, jwtManager),
		eventSender: eventSenderUseCase,
	}
}

func initServers(cfg *config.Config, uc useCases, jwtManager *jwt.Manager, l logger.Interface) servers {
	// RabbitMQ RPC Server
	rmqRouter := amqprpc.NewRouter(uc.translation, uc.user, jwtManager, l)

	rmqServer, err := rmqRPCServer.New(cfg.RMQ.URL, cfg.RMQ.ServerExchange, rmqRouter, l)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - rmqServer - server.New: %w", err))
	}

	// NATS RPC Server
	natsRouter := natsrpc.NewRouter(uc.translation, uc.user, jwtManager, l)

	natsServer, err := natsRPCServer.New(cfg.NATS.URL, cfg.NATS.ServerExchange, natsRouter, l)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - natsServer - server.New: %w", err))
	}

	// gRPC Server
	grpcServer := grpcserver.New(
		l,
		grpcserver.Port(cfg.GRPC.Port),
		grpcserver.ServerOptions(
			pbgrpc.UnaryInterceptor(grpcmw.AuthInterceptor(jwtManager)),
			pbgrpc.StatsHandler(otelgrpc.NewServerHandler()),
		),
	)
	grpc.NewRouter(grpcServer.App, uc.translation, uc.user, l)

	// HTTP Server
	httpServer := httpserver.New(l, httpserver.Port(cfg.HTTP.Port), httpserver.Prefork(cfg.HTTP.UsePreforkMode))
	restapi.NewRouter(httpServer.App, cfg, uc.translation, uc.user, uc.note, jwtManager, l)

	// SocketIO Server
	socketIOServer := socketioserver.New(l)
	io := socketIOServer.IO()
	socketio.NewRouter(io, cfg, l)
	uc.eventSender.SetIO(io)

	return servers{
		rmq:      rmqServer,
		nats:     natsServer,
		grpc:     grpcServer,
		http:     httpServer,
		socketio: socketIOServer,
	}
}

func (s *servers) startServers() {
	s.rmq.Start()
	s.nats.Start()
	s.grpc.Start()
	s.http.Start()
	s.socketio.Start()
}

func (s *servers) waitForShutdown(l logger.Interface) {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	var err error

	select {
	case sig := <-interrupt:
		l.Info("app - Run - signal: %s", sig.String())
	case err = <-s.http.Notify():
		l.Error(fmt.Errorf("app - Run - httpServer.Notify: %w", err))
	case err = <-s.grpc.Notify():
		l.Error(fmt.Errorf("app - Run - grpcServer.Notify: %w", err))
	case err = <-s.rmq.Notify():
		l.Error(fmt.Errorf("app - Run - rmqServer.Notify: %w", err))
	case err = <-s.nats.Notify():
		l.Error(fmt.Errorf("app - Run - natsServer.Notify: %w", err))
	case err = <-s.socketio.Notify():
		l.Error(fmt.Errorf("app - Run - socketioServer.Notify: %w", err))
	}

	s.shutdownServers(l)
}

func (s *servers) shutdownServers(l logger.Interface) {
	if err := s.http.Shutdown(); err != nil {
		l.Error(fmt.Errorf("app - Run - httpServer.Shutdown: %w", err))
	}

	if err := s.grpc.Shutdown(); err != nil {
		l.Error(fmt.Errorf("app - Run - grpcServer.Shutdown: %w", err))
	}

	if err := s.rmq.Shutdown(); err != nil {
		l.Error(fmt.Errorf("app - Run - rmqServer.Shutdown: %w", err))
	}

	if err := s.nats.Shutdown(); err != nil {
		l.Error(fmt.Errorf("app - Run - natsServer.Shutdown: %w", err))
	}

	if err := s.socketio.Shutdown(); err != nil {
		l.Error(fmt.Errorf("app - Run - socketioServer.Shutdown: %w", err))
	}
}

// Run creates objects via constructors.
func Run(cfg *config.Config) {
	l := logger.New(cfg.Log.Level)

	ctx := context.Background()

	// Tracing
	shutdownTracing, err := tracing.New(ctx, tracing.Config{
		Enabled:     cfg.Tracing.Enabled,
		ServiceName: cfg.App.Name,
		Version:     cfg.App.Version,
		Endpoint:    cfg.Tracing.OTLPEndpoint,
		Insecure:    cfg.Tracing.OTLPInsecure,
		SampleRate:  cfg.Tracing.SampleRate,
	})
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - tracing.New: %w", err))
	}
	defer func() {
		if err := shutdownTracing(ctx); err != nil {
			l.Error(fmt.Errorf("app - Run - shutdownTracing: %w", err))
		}
	}()

	// Repository
	pg, err := postgres.New(cfg.PG.URL, postgres.MaxPoolSize(cfg.PG.PoolMax))
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - postgres.New: %w", err))
	}
	defer pg.Close()

	// JWT
	jwtManager := jwt.New(cfg.JWT.Secret, cfg.JWT.TokenExpiry)

	uc := initUseCases(pg, jwtManager)
	s := initServers(cfg, uc, jwtManager, l)
	s.startServers()
	s.waitForShutdown(l)
}

package grpc

import (
	v1 "github.com/kshart/letsgo-28112026/internal/controller/grpc/v1"
	"github.com/kshart/letsgo-28112026/internal/usecase"
	"github.com/kshart/letsgo-28112026/pkg/logger"

	pbgrpc "google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// NewRouter -.
func NewRouter(app *pbgrpc.Server, t usecase.Translation, u usecase.User, l logger.Interface) {
	{
		v1.NewAuthRoutes(app, u, l)
		v1.NewTranslationRoutes(app, t, l)
	}

	reflection.Register(app)
}

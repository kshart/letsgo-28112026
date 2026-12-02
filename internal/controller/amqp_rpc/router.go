package v1

import (
	v1 "github.com/kshart/letsgo-28112026/internal/controller/amqp_rpc/v1"
	"github.com/kshart/letsgo-28112026/internal/usecase"
	"github.com/kshart/letsgo-28112026/pkg/jwt"
	"github.com/kshart/letsgo-28112026/pkg/logger"
	"github.com/kshart/letsgo-28112026/pkg/rabbitmq/rmq_rpc/server"
)

// NewRouter -.
func NewRouter(t usecase.Translation, u usecase.User, j *jwt.Manager, l logger.Interface) map[string]server.CallHandler {
	routes := make(map[string]server.CallHandler)

	{
		v1.NewRoutes(routes, t, u, j, l)
	}

	return routes
}

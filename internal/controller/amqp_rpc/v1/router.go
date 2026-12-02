package v1

import (
	"github.com/kshart/letsgo-28112026/internal/usecase"
	"github.com/kshart/letsgo-28112026/pkg/jwt"
	"github.com/kshart/letsgo-28112026/pkg/logger"
	"github.com/kshart/letsgo-28112026/pkg/rabbitmq/rmq_rpc/server"

	"github.com/go-playground/validator/v10"
)

// NewRoutes -.
func NewRoutes(routes map[string]server.CallHandler, t usecase.Translation, u usecase.User, j *jwt.Manager, l logger.Interface) {
	r := &V1{t: t, u: u, j: j, l: l, v: validator.New(validator.WithRequiredStructEnabled())}

	routes["v1.auth.register"] = r.register()
	routes["v1.auth.login"] = r.login()

	routes["v1.translation.getHistory"] = r.getHistory()
	routes["v1.translation.translate"] = r.translate()
}

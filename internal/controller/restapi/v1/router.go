package v1

import (
	"github.com/kshart/letsgo-28112026/internal/controller/restapi/middleware"
	"github.com/kshart/letsgo-28112026/internal/usecase"
	"github.com/kshart/letsgo-28112026/pkg/jwt"
	"github.com/kshart/letsgo-28112026/pkg/logger"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
)

// NewRoutes -.
func NewRoutes(apiV1Group fiber.Router, t usecase.Translation, u usecase.User, n usecase.Note, jwtManager *jwt.Manager, l logger.Interface) {
	r := &V1{
		t: t,
		u: u,
		l: l,
		n: n,
		v: validator.New(validator.WithRequiredStructEnabled()),
	}

	// Public routes
	authGroup := apiV1Group.Group("/auth")
	{
		authGroup.Post("/register", r.register)
		authGroup.Post("/login", r.login)
	}

	// Protected routes
	protected := apiV1Group.Group("", middleware.Auth(jwtManager))

	userGroup := protected.Group("/user")
	{
		userGroup.Get("/profile", r.profile)
	}

	translationGroup := protected.Group("/translation")
	{
		translationGroup.Get("/history", r.history)
		translationGroup.Post("/do-translate", r.doTranslate)
	}

	noteGroup := protected.Group("/notes")
	{
		noteGroup.Get("/", r.noteSearch)
		noteGroup.Post("/", r.noteCreate)
		noteGroup.Get("/:uuid", r.noteGet)
		noteGroup.Put("/:uuid", r.noteUpdate)
		noteGroup.Post("/:uuid/delete", r.noteDelete)
	}
}

package v1

import (
	"github.com/kshart/letsgo-28112026/internal/usecase"
	"github.com/kshart/letsgo-28112026/pkg/jwt"
	"github.com/kshart/letsgo-28112026/pkg/logger"

	"github.com/go-playground/validator/v10"
)

// V1 -.
type V1 struct {
	t usecase.Translation
	u usecase.User
	j *jwt.Manager
	l logger.Interface
	v *validator.Validate
}

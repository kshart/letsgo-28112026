package v1

import (
	v1 "github.com/kshart/letsgo-28112026/docs/proto/v1"
	"github.com/kshart/letsgo-28112026/internal/usecase"
	"github.com/kshart/letsgo-28112026/pkg/logger"

	"github.com/go-playground/validator/v10"
)

// TranslationController -.
type TranslationController struct {
	v1.UnimplementedTranslationServer

	t usecase.Translation
	l logger.Interface
	v *validator.Validate
}

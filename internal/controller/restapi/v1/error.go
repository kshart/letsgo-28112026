package v1

import (
	"strings"

	"github.com/kshart/letsgo-28112026/internal/controller/restapi/v1/response"

	"github.com/gofiber/fiber/v3"
)

func errorResponse(ctx fiber.Ctx, code int, msg ...string) error {
	return ctx.Status(code).JSON(response.Error{Error: strings.Join(msg, "\n")})
}

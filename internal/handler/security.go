// Package handler
package handler

import (
	"context"
	"errors"
	"log/slog"
	"slices"

	"github.com/tuanyang-qiu/ogen-demo/internal/handler/ogen"
)

var ErrUnauthenticated = errors.New("unauthenticated")
var ErrInsufficientPermission = errors.New("insufficient permission")

var demoGrants = map[string][]string{
	"reader": {"api-catalog:product-read"},
	"writer": {"api-catalog:product-read", "api-catalog:product-write"},
}

type SecurityHandler struct {
	logger *slog.Logger
}

func NewSecurityHandler(logger *slog.Logger) *SecurityHandler {
	return &SecurityHandler{logger: logger}
}

func (h *SecurityHandler) HandleJwtAuth(ctx context.Context,
	operationName ogen.OperationName,
	t ogen.JwtAuth,
) (context.Context, error) {

	granted, ok := demoGrants[t.Token]
	if !ok {
		h.logger.WarnContext(ctx, "unknown token", slog.String("operation", operationName))

		return nil, ErrUnauthenticated
	}
	if !hasAnyScope(t.Roles, granted) {
		h.logger.WarnContext(ctx, "insufficient permission",
			slog.String("operation", operationName),
			slog.Any("required", t.Roles),
			slog.Any("granted", granted),
		)
		return nil, ErrInsufficientPermission
	}

	return ctx, nil
}

var _ ogen.SecurityHandler = (*SecurityHandler)(nil)

func hasAnyScope(required, granted []string) bool {
	if len(required) == 0 {
		return true
	}

	for _, scope := range required {
		if slices.Contains(granted, scope) {
			return true
		}
	}
	return false

}

// Package handler
package handler

import (
	"context"
	"errors"
	"log/slog"
	"slices"

	"github.com/tuanyang-qiu/ogen-demo/internal/auth"
	"github.com/tuanyang-qiu/ogen-demo/internal/handler/ogen"
)

var ErrUnauthenticated = errors.New("unauthenticated")
var ErrInsufficientPermission = errors.New("insufficient permission")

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
	// auth.Middleware already worked out who the caller is; t.Token is not used.
	id, ok := auth.FromContext(ctx)
	if !ok {
		h.logger.WarnContext(ctx, "no identity in context", slog.String("operation", operationName))

		return nil, ErrUnauthenticated
	}
	if !hasAnyScope(t.Roles, id.Scopes) {
		h.logger.WarnContext(ctx, "insufficient permission",
			slog.String("operation", operationName),
			slog.Any("required", t.Roles),
			slog.Any("granted", id.Scopes),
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

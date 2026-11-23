// Package auth finds out who is calling. It is plain net/http middleware that
// runs outside ogen, like lib-go-foundation's middleware/auth in BidOne.
package auth

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
)

type Identity struct {
	Subject string
	Scopes  []string
}

type ctxKey struct{}

var demoGrants = map[string][]string{
	"reader": {"api-catalog:product-read"},
	"writer": {"api-catalog:product-read", "api-catalog:product-write"},
}

func FromContext(ctx context.Context) (Identity, bool) {
	id, ok := ctx.Value(ctxKey{}).(Identity)

	return id, ok
}

func Middleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := callerToken(r)
		if scopes, ok := demoGrants[token]; ok {
			id := Identity{Subject: token, Scopes: scopes}
			r = r.WithContext(context.WithValue(r.Context(), ctxKey{}, id))
		}

		logger.InfoContext(r.Context(), "request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.String("subject", token),
		)

		next.ServeHTTP(w, r)
	})
}

func callerToken(r *http.Request) string {
	if user := r.Header.Get("X-Demo-User"); user != "" {
		return user
	}

	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")

	return token
}

// Package app composes the function: credentials → token issuer → database → use case →
// handler. Shared by cmd/lambda and cmd/local so both run the same code.
package app

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/Os-Fiapudos/automotive-workshop-lambda-auth/internal/authn"
	"github.com/Os-Fiapudos/automotive-workshop-lambda-auth/internal/httpapi"
	"github.com/Os-Fiapudos/automotive-workshop-lambda-auth/internal/secrets"
	"github.com/Os-Fiapudos/automotive-workshop-lambda-auth/internal/store"
	"github.com/Os-Fiapudos/automotive-workshop-lambda-auth/internal/token"
)

// DefaultTTL is the customer token lifetime (D20).
const DefaultTTL = time.Hour

// NewLogger is a JSON logger, like the API's (specs/observability/ BR1 there).
func NewLogger(w io.Writer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, nil)).With("service", "automotive-workshop-lambda-auth")
}

// Build resolves the configuration and returns the handler. TOKEN_TTL (a Go duration)
// overrides the 1 h default.
func Build(ctx context.Context, lookup func(string) (string, bool), fetcher secrets.Fetcher, logger *slog.Logger) (http.Handler, error) {
	credentials, err := secrets.Resolve(ctx, lookup, fetcher)
	if err != nil {
		return nil, err
	}
	ttl := DefaultTTL
	if raw, ok := lookup("TOKEN_TTL"); ok && raw != "" {
		parsed, err := time.ParseDuration(raw)
		if err != nil || parsed <= 0 {
			return nil, fmt.Errorf("invalid TOKEN_TTL %q", raw)
		}
		ttl = parsed
	}
	issuer, err := token.NewIssuer(credentials.JWTSecret, ttl)
	if err != nil {
		return nil, err
	}
	pool, err := store.NewPool(ctx, credentials.DatabaseURL)
	if err != nil {
		return nil, err
	}
	return httpapi.NewHandler(authn.NewService(store.NewCustomers(pool), issuer), logger), nil
}

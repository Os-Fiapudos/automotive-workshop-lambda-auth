// Package secrets resolves the function's two credentials: JWT_SECRET (the same value the
// API uses) and DATABASE_URL (the read-only user). In AWS they come from Secrets Manager —
// JWT_SECRET_ARN points at automotive-workshop/<env>/app and DATABASE_URL_SECRET_ARN at
// automotive-workshop/<env>/database-lambda, both JSON objects — so no credential is ever
// a plain Lambda environment variable. Locally they come from JWT_SECRET/DATABASE_URL.
package secrets

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Fetcher returns a secret's SecretString.
type Fetcher interface {
	SecretString(ctx context.Context, id string) (string, error)
}

// Credentials are what the function needs.
type Credentials struct {
	JWTSecret   string
	DatabaseURL string
}

// Resolve reads the credentials. lookup is os.LookupEnv in production; fetcher may be nil
// when neither *_SECRET_ARN is set.
func Resolve(ctx context.Context, lookup func(string) (string, bool), fetcher Fetcher) (Credentials, error) {
	jwtSecret, err := resolveOne(ctx, lookup, fetcher, "JWT_SECRET", "JWT_SECRET_ARN")
	if err != nil {
		return Credentials{}, err
	}
	databaseURL, err := resolveOne(ctx, lookup, fetcher, "DATABASE_URL", "DATABASE_URL_SECRET_ARN")
	if err != nil {
		return Credentials{}, err
	}
	return Credentials{JWTSecret: jwtSecret, DatabaseURL: databaseURL}, nil
}

// resolveOne reads name from the secret whose ARN is in arnVariable (a JSON object holding
// name, or a plain string), or else from the name variable. Errors never carry a value.
func resolveOne(ctx context.Context, lookup func(string) (string, bool), fetcher Fetcher, name, arnVariable string) (string, error) {
	if arn, ok := lookup(arnVariable); ok && arn != "" {
		if fetcher == nil {
			return "", fmt.Errorf("%s is set but no Secrets Manager client is configured", arnVariable)
		}
		raw, err := fetcher.SecretString(ctx, arn)
		if err != nil {
			return "", fmt.Errorf("reading %s from Secrets Manager: %w", name, err)
		}
		value, err := extract(raw, name)
		if err != nil {
			return "", err
		}
		return value, nil
	}
	if value, ok := lookup(name); ok && value != "" {
		return value, nil
	}
	return "", fmt.Errorf("%s is not configured (set %s or %s)", name, arnVariable, name)
}

func extract(raw, name string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if !strings.HasPrefix(trimmed, "{") {
		if trimmed == "" {
			return "", fmt.Errorf("the secret for %s is empty", name)
		}
		return trimmed, nil
	}
	var object map[string]any
	if err := json.Unmarshal([]byte(trimmed), &object); err != nil {
		return "", fmt.Errorf("the secret for %s is not valid JSON", name)
	}
	value, ok := object[name].(string)
	if !ok || value == "" {
		return "", errors.New("the secret has no " + name + " key")
	}
	return value, nil
}

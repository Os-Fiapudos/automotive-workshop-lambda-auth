package secrets

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type mapFetcher map[string]string

func (m mapFetcher) SecretString(_ context.Context, id string) (string, error) {
	value, ok := m[id]
	if !ok {
		return "", errors.New("ResourceNotFoundException")
	}
	return value, nil
}

func env(values map[string]string) func(string) (string, bool) {
	return func(name string) (string, bool) {
		value, ok := values[name]
		return value, ok
	}
}

func TestResolveFromSecretsManagerJSON(t *testing.T) {
	fetcher := mapFetcher{
		"arn:app": `{"JWT_SECRET":"from-app-secret","ADMIN_PASSWORD":"ignored"}`,
		"arn:db":  `{"DATABASE_URL":"postgres://lambda:pw@rds:5432/db?sslmode=require"}`,
	}
	got, err := Resolve(context.Background(), env(map[string]string{
		"JWT_SECRET_ARN": "arn:app", "DATABASE_URL_SECRET_ARN": "arn:db",
		"JWT_SECRET": "env-value-must-lose",
	}), fetcher)
	if err != nil {
		t.Fatal(err)
	}
	if got.JWTSecret != "from-app-secret" || !strings.HasPrefix(got.DatabaseURL, "postgres://lambda:") {
		t.Fatalf("got %+v", got)
	}
}

func TestResolvePlainStringSecretAndEnvironment(t *testing.T) {
	got, err := Resolve(context.Background(), env(map[string]string{
		"JWT_SECRET_ARN": "arn:plain", "DATABASE_URL": "postgres://local",
	}), mapFetcher{"arn:plain": "  plain-secret \n"})
	if err != nil {
		t.Fatal(err)
	}
	if got.JWTSecret != "plain-secret" || got.DatabaseURL != "postgres://local" {
		t.Fatalf("got %+v", got)
	}
}

func TestResolveErrorsNeverCarryValues(t *testing.T) {
	cases := map[string]struct {
		vars    map[string]string
		fetcher Fetcher
	}{
		"nothing configured": {map[string]string{}, nil},
		"arn without client": {map[string]string{"JWT_SECRET_ARN": "arn:x"}, nil},
		"missing secret":     {map[string]string{"JWT_SECRET_ARN": "arn:x"}, mapFetcher{}},
		"missing key":        {map[string]string{"JWT_SECRET_ARN": "arn:x"}, mapFetcher{"arn:x": `{"OTHER":"s3cret-value"}`}},
		"bad json":           {map[string]string{"JWT_SECRET_ARN": "arn:x"}, mapFetcher{"arn:x": `{"JWT_SECRET": s3cret-value`}},
		"empty":              {map[string]string{"JWT_SECRET_ARN": "arn:x"}, mapFetcher{"arn:x": "  "}},
	}
	for name, tc := range cases {
		_, err := Resolve(context.Background(), env(tc.vars), tc.fetcher)
		if err == nil {
			t.Fatalf("%s: want an error", name)
		}
		if strings.Contains(err.Error(), "s3cret-value") {
			t.Fatalf("%s: the error leaks a value: %v", name, err)
		}
	}
}

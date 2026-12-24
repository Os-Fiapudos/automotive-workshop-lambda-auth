package store

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Os-Fiapudos/automotive-workshop-lambda-auth/internal/authn"
)

// Integration test against the API's database with its seed (docs/data-model/seed.sql in
// automotive-workshop-api: João 12345678909 ACTIVE, Carlos 11122233396 INACTIVE). Skipped
// without DATABASE_URL, like the API's integration tests.
func TestFindByDocumentAgainstTheSeed(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := NewPool(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Skipf("database unreachable: %v", err)
	}
	customers := NewCustomers(pool)

	active, err := customers.FindByDocument(ctx, "12345678909")
	if err != nil || !active.Active || active.ID == "" {
		t.Fatalf("active seed customer: %+v %v", active, err)
	}
	inactive, err := customers.FindByDocument(ctx, "11122233396")
	if err != nil || inactive.Active {
		t.Fatalf("inactive seed customer: %+v %v", inactive, err)
	}
	if _, err := customers.FindByDocument(ctx, "52998224725"); !errors.Is(err, authn.ErrCustomerNotFound) {
		t.Fatalf("unknown document: %v", err)
	}
}

func TestNewPoolNeverEchoesTheURL(t *testing.T) {
	_, err := NewPool(context.Background(), "postgres://user:s3cret@%zz")
	if err == nil {
		t.Fatal("an invalid URL must fail")
	}
	if got := err.Error(); got != "invalid DATABASE_URL" {
		t.Fatalf("error must not carry the URL: %q", got)
	}
}

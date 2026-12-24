// Package store reads customers from the API's PostgreSQL database with a read-only user
// (lambda_auth_<env>, created by automotive-workshop-infra-db): SELECT on customers only.
package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Os-Fiapudos/automotive-workshop-lambda-auth/internal/authn"
)

// Customers is the pgx implementation of authn.CustomerFinder.
type Customers struct {
	pool *pgxpool.Pool
}

// NewPool opens a small pool: a Lambda instance serves one request at a time.
func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, errors.New("invalid DATABASE_URL") // never echo the URL: it holds the password
	}
	config.MaxConns = 2
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("opening the database pool: %w", err)
	}
	return pool, nil
}

// NewCustomers wraps pool.
func NewCustomers(pool *pgxpool.Pool) *Customers {
	return &Customers{pool: pool}
}

// FindByDocument returns the customer whose normalized document is normalizedDocument
// (the API stores documents normalized — docs/data-model/schema.sql in the API).
func (customers *Customers) FindByDocument(ctx context.Context, normalizedDocument string) (authn.Customer, error) {
	var customer authn.Customer
	err := customers.pool.QueryRow(ctx,
		`SELECT id::text, status = 'ACTIVE' FROM customers WHERE document = $1`, normalizedDocument,
	).Scan(&customer.ID, &customer.Active)
	if errors.Is(err, pgx.ErrNoRows) {
		return authn.Customer{}, authn.ErrCustomerNotFound
	}
	if err != nil {
		return authn.Customer{}, fmt.Errorf("looking the customer up: %w", err)
	}
	return customer, nil
}

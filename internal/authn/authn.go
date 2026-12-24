// Package authn is the use case of the function (specs/cpf-authentication/ BR1–BR6):
// validate the document, find the customer, decide, issue the token.
package authn

import (
	"context"
	"errors"

	"github.com/Os-Fiapudos/automotive-workshop-lambda-auth/internal/document"
)

var (
	// ErrInvalidDocument: missing, wrong length or wrong check digits → 400 (D20).
	ErrInvalidDocument = errors.New("invalid document")
	// ErrUnauthorized: no customer with the document, or an inactive one → the same
	// generic 401 (D20, BR3: the answer never tells which).
	ErrUnauthorized = errors.New("invalid credentials")
	// ErrCustomerNotFound is what a CustomerFinder returns when nothing matches.
	ErrCustomerNotFound = errors.New("customer not found")
)

// Customer is what the function needs to know about a customer.
type Customer struct {
	ID     string
	Active bool
}

// CustomerFinder looks a customer up by its normalized document.
type CustomerFinder interface {
	FindByDocument(ctx context.Context, normalizedDocument string) (Customer, error)
}

// TokenIssuer signs the customer token.
type TokenIssuer interface {
	Issue(customerID string) (token string, expiresIn int, err error)
}

// Result is a successful login.
type Result struct {
	AccessToken string
	ExpiresIn   int
}

// Service authenticates customers by CPF/CNPJ.
type Service struct {
	customers CustomerFinder
	tokens    TokenIssuer
}

// NewService builds the use case.
func NewService(customers CustomerFinder, tokens TokenIssuer) *Service {
	return &Service{customers: customers, tokens: tokens}
}

// Login validates raw (CPF or CNPJ, with or without punctuation) and returns a token for
// an active customer. Any other error is internal (500).
func (service *Service) Login(ctx context.Context, raw string) (Result, error) {
	parsed, err := document.New(raw)
	if err != nil {
		return Result{}, ErrInvalidDocument
	}
	customer, err := service.customers.FindByDocument(ctx, parsed.Value)
	if errors.Is(err, ErrCustomerNotFound) {
		return Result{}, ErrUnauthorized
	}
	if err != nil {
		return Result{}, err
	}
	if !customer.Active {
		return Result{}, ErrUnauthorized
	}
	signed, expiresIn, err := service.tokens.Issue(customer.ID)
	if err != nil {
		return Result{}, err
	}
	return Result{AccessToken: signed, ExpiresIn: expiresIn}, nil
}

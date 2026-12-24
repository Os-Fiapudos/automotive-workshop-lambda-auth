// Package token issues the customer JWT (specs/cpf-authentication/ BR4 in
// automotive-workshop-api): HS256 signed with the same JWT_SECRET as the API, sub = the
// customer's id, role = "customer", iat and exp. The claim names and values are the
// contract with the API's internal/shared/token.Verify — see contract_test.go.
package token

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// RoleCustomer is the only role this function issues (ADR-001).
const RoleCustomer = "customer"

// MinSecretLength mirrors the API's minimum JWT_SECRET length (32 bytes).
const MinSecretLength = 32

// ErrWeakSecret is returned by NewIssuer for a secret shorter than MinSecretLength.
var ErrWeakSecret = errors.New("JWT secret must be at least 32 bytes")

// Issuer signs customer tokens.
type Issuer struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

// NewIssuer returns an Issuer for secret and ttl (D20: 1 h).
func NewIssuer(secret string, ttl time.Duration) (*Issuer, error) {
	if len(secret) < MinSecretLength {
		return nil, ErrWeakSecret
	}
	if ttl <= 0 {
		return nil, errors.New("token TTL must be positive")
	}
	return &Issuer{secret: []byte(secret), ttl: ttl, now: time.Now}, nil
}

// Issue signs a token for customerID, returning it and its lifetime in seconds.
func (issuer *Issuer) Issue(customerID string) (string, int, error) {
	if customerID == "" {
		return "", 0, errors.New("empty subject")
	}
	now := issuer.now()
	claims := jwt.MapClaims{
		"sub":  customerID,
		"role": RoleCustomer,
		"iat":  now.Unix(),
		"exp":  now.Add(issuer.ttl).Unix(),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(issuer.secret)
	if err != nil {
		return "", 0, err
	}
	return signed, int(issuer.ttl.Seconds()), nil
}

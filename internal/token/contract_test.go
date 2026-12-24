package token

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "0123456789abcdef0123456789abcdef"

// apiVerify reproduces the rules of automotive-workshop-api's
// internal/shared/token.Manager.Verify: HS256 only, exp required, non-empty sub, role
// "admin" or "customer". If the API changes them, change this test with it.
func apiVerify(t *testing.T, signed, secret string) (subject, role string) {
	t.Helper()
	type wire struct {
		jwt.RegisteredClaims
		Role string `json:"role"`
	}
	var claims wire
	_, err := jwt.ParseWithClaims(signed, &claims, func(*jwt.Token) (any, error) { return []byte(secret), nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
	if err != nil {
		t.Fatalf("the API would reject this token: %v", err)
	}
	if claims.Subject == "" || (claims.Role != "admin" && claims.Role != "customer") {
		t.Fatalf("the API would reject this token: sub=%q role=%q", claims.Subject, claims.Role)
	}
	return claims.Subject, claims.Role
}

func TestIssuedTokenPassesTheAPIVerification(t *testing.T) {
	issuer, err := NewIssuer(testSecret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	signed, expiresIn, err := issuer.Issue("a0000000-0000-0000-0000-000000000001")
	if err != nil {
		t.Fatal(err)
	}
	if expiresIn != 3600 {
		t.Fatalf("expires_in = %d, want 3600 (D20)", expiresIn)
	}
	subject, role := apiVerify(t, signed, testSecret)
	if subject != "a0000000-0000-0000-0000-000000000001" || role != RoleCustomer {
		t.Fatalf("got sub=%q role=%q", subject, role)
	}
}

func TestIssuedTokenHasOneHourLifetime(t *testing.T) {
	issuer, _ := NewIssuer(testSecret, time.Hour)
	fixed := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	issuer.now = func() time.Time { return fixed }
	signed, _, err := issuer.Issue("id")
	if err != nil {
		t.Fatal(err)
	}
	claims := jwt.MapClaims{}
	if _, _, err := jwt.NewParser().ParseUnverified(signed, claims); err != nil {
		t.Fatal(err)
	}
	if claims["exp"].(float64)-claims["iat"].(float64) != 3600 {
		t.Fatalf("exp - iat = %v", claims["exp"].(float64)-claims["iat"].(float64))
	}
}

func TestAnotherSecretIsRejectedByTheAPI(t *testing.T) {
	issuer, _ := NewIssuer(testSecret, time.Hour)
	signed, _, _ := issuer.Issue("id")
	_, err := jwt.Parse(signed, func(*jwt.Token) (any, error) { return []byte(strings.Repeat("x", 32)), nil })
	if err == nil {
		t.Fatal("a token must not verify with another secret")
	}
}

func TestNewIssuerValidation(t *testing.T) {
	if _, err := NewIssuer("short", time.Hour); err != ErrWeakSecret {
		t.Fatalf("short secret: %v", err)
	}
	if _, err := NewIssuer(testSecret, 0); err == nil {
		t.Fatal("zero TTL must fail")
	}
	issuer, _ := NewIssuer(testSecret, time.Hour)
	if _, _, err := issuer.Issue(""); err == nil {
		t.Fatal("empty subject must fail")
	}
}

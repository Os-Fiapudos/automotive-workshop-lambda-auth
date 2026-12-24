package authn

import (
	"context"
	"errors"
	"testing"
)

type fakeFinder struct {
	byDocument map[string]Customer
	err        error
	asked      string
}

func (f *fakeFinder) FindByDocument(_ context.Context, normalized string) (Customer, error) {
	f.asked = normalized
	if f.err != nil {
		return Customer{}, f.err
	}
	customer, ok := f.byDocument[normalized]
	if !ok {
		return Customer{}, ErrCustomerNotFound
	}
	return customer, nil
}

type fakeIssuer struct{ err error }

func (f fakeIssuer) Issue(id string) (string, int, error) {
	if f.err != nil {
		return "", 0, f.err
	}
	return "token-for-" + id, 3600, nil
}

func newService(finder *fakeFinder, issuer fakeIssuer) *Service {
	return NewService(finder, issuer)
}

func TestLoginActiveCustomerByCPFAndCNPJ(t *testing.T) {
	finder := &fakeFinder{byDocument: map[string]Customer{
		"12345678909":    {ID: "cpf-customer", Active: true},
		"12345678000195": {ID: "cnpj-customer", Active: true},
		"12ABC345000188": {ID: "alnum-customer", Active: true},
	}}
	service := newService(finder, fakeIssuer{})
	for raw, want := range map[string]string{
		"123.456.789-09":     "token-for-cpf-customer",
		"12.345.678/0001-95": "token-for-cnpj-customer",
		"12.abc.345/0001-88": "token-for-alnum-customer",
	} {
		result, err := service.Login(context.Background(), raw)
		if err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
		if result.AccessToken != want || result.ExpiresIn != 3600 {
			t.Fatalf("%s: got %+v", raw, result)
		}
	}
	if _, err := service.Login(context.Background(), "12.abc.345/0001-88"); err != nil {
		t.Fatal(err)
	}
	if finder.asked != "12ABC345000188" {
		t.Fatalf("the finder must receive the normalized document, got %q", finder.asked)
	}
}

func TestLoginInvalidDocument(t *testing.T) {
	finder := &fakeFinder{}
	service := newService(finder, fakeIssuer{})
	for _, raw := range []string{"", "123", "123.456.789-00", "11111111111", "12.345.678/0001-00"} {
		if _, err := service.Login(context.Background(), raw); !errors.Is(err, ErrInvalidDocument) {
			t.Fatalf("%q: got %v", raw, err)
		}
	}
	if finder.asked != "" {
		t.Fatal("an invalid document must not reach the database")
	}
}

func TestLoginUnknownAndInactiveAreTheSame(t *testing.T) {
	finder := &fakeFinder{byDocument: map[string]Customer{"11122233396": {ID: "x", Active: false}}}
	service := newService(finder, fakeIssuer{})
	_, unknown := service.Login(context.Background(), "529.982.247-25")
	_, inactive := service.Login(context.Background(), "111.222.333-96")
	if !errors.Is(unknown, ErrUnauthorized) || !errors.Is(inactive, ErrUnauthorized) {
		t.Fatalf("unknown=%v inactive=%v", unknown, inactive)
	}
}

func TestLoginInternalErrors(t *testing.T) {
	boom := errors.New("db down")
	service := newService(&fakeFinder{err: boom}, fakeIssuer{})
	if _, err := service.Login(context.Background(), "123.456.789-09"); !errors.Is(err, boom) {
		t.Fatalf("finder error: %v", err)
	}
	service = newService(&fakeFinder{byDocument: map[string]Customer{"12345678909": {ID: "a", Active: true}}}, fakeIssuer{err: boom})
	if _, err := service.Login(context.Background(), "123.456.789-09"); !errors.Is(err, boom) {
		t.Fatalf("issuer error: %v", err)
	}
}

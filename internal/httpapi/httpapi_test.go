package httpapi

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Os-Fiapudos/automotive-workshop-lambda-auth/internal/authn"
)

type fakeService struct {
	result authn.Result
	err    error
	got    string
}

func (f *fakeService) Login(_ context.Context, raw string) (authn.Result, error) {
	f.got = raw
	return f.result, f.err
}

func post(t *testing.T, handler http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, Path, strings.NewReader(body)))
	return recorder
}

func TestLoginSuccess(t *testing.T) {
	service := &fakeService{result: authn.Result{AccessToken: "jwt", ExpiresIn: 3600}}
	response := post(t, NewHandler(service, nil), `{"document":"123.456.789-09"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("status %d", response.Code)
	}
	want := `{"access_token":"jwt","token_type":"Bearer","expires_in":3600}`
	if strings.TrimSpace(response.Body.String()) != want {
		t.Fatalf("body %s", response.Body)
	}
	if service.got != "123.456.789-09" {
		t.Fatalf("raw document forwarded: %q", service.got)
	}
}

func TestLoginErrorsAndNoDocumentInLogs(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	cases := []struct {
		err    error
		body   string
		status int
		code   string
	}{
		{authn.ErrInvalidDocument, `{"document":"123.456.789-00"}`, 400, "INVALID_DOCUMENT"},
		{nil, `not json`, 400, "INVALID_DOCUMENT"},
		{nil, `{"document":"` + strings.Repeat("1", 2000) + `"}`, 400, "INVALID_DOCUMENT"},
		{authn.ErrUnauthorized, `{"document":"529.982.247-25"}`, 401, "UNAUTHORIZED"},
		{errors.New("pq: connection refused at 10.0.0.1"), `{"document":"123.456.789-09"}`, 500, "INTERNAL_ERROR"},
	}
	for _, tc := range cases {
		response := post(t, NewHandler(&fakeService{err: tc.err}, logger), tc.body)
		if response.Code != tc.status || !strings.Contains(response.Body.String(), `"code":"`+tc.code+`"`) {
			t.Fatalf("%s: %d %s", tc.body, response.Code, response.Body)
		}
		if strings.Contains(response.Body.String(), "10.0.0.1") {
			t.Fatal("internal details must not reach the client")
		}
	}
	for _, document := range []string{"123.456.789-00", "529.982.247-25", "12345678909"} {
		if strings.Contains(logs.String(), document) {
			t.Fatalf("a document reached the logs: %s", logs.String())
		}
	}
}

// AC4: unknown and inactive customers get byte-identical answers.
func TestUnauthorizedIsAlwaysTheSameBody(t *testing.T) {
	first := post(t, NewHandler(&fakeService{err: authn.ErrUnauthorized}, nil), `{"document":"a"}`)
	second := post(t, NewHandler(&fakeService{err: authn.ErrUnauthorized}, nil), `{"document":"b"}`)
	if first.Body.String() != second.Body.String() {
		t.Fatal("401 bodies differ")
	}
}

func TestMethodNotAllowed(t *testing.T) {
	recorder := httptest.NewRecorder()
	NewHandler(&fakeService{}, nil).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, Path, nil))
	if recorder.Code != http.StatusMethodNotAllowed || recorder.Header().Get("Allow") != "POST" {
		t.Fatalf("got %d", recorder.Code)
	}
}

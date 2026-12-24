package lambdaadapter

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

func echo() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("X-Seen-Correlation", r.Header.Get("X-Correlation-ID"))
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte(r.Method + " " + r.URL.RequestURI() + " " + string(body)))
	})
}

func event(body string, base64Encoded bool) events.APIGatewayV2HTTPRequest {
	request := events.APIGatewayV2HTTPRequest{
		RawPath:         "/api/v1/auth/customer/login",
		RawQueryString:  "a=1",
		Headers:         map[string]string{"content-type": "application/json"},
		Body:            body,
		IsBase64Encoded: base64Encoded,
	}
	request.RequestContext.HTTP.Method = http.MethodPost
	request.RequestContext.RequestID = "req-123"
	return request
}

func TestHandleRoundTrip(t *testing.T) {
	response, err := Handle(context.Background(), echo(), event(`{"document":"x"}`, false))
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusTeapot {
		t.Fatalf("status %d", response.StatusCode)
	}
	if response.Body != `POST /api/v1/auth/customer/login?a=1 {"document":"x"}` {
		t.Fatalf("body %q", response.Body)
	}
	if response.Headers["X-Seen-Correlation"] != "req-123" {
		t.Fatal("the API Gateway request id must become the correlation id")
	}
}

func TestHandleBase64Body(t *testing.T) {
	encoded := base64.StdEncoding.EncodeToString([]byte(`{"document":"y"}`))
	response, _ := Handle(context.Background(), echo(), event(encoded, true))
	if response.Body != `POST /api/v1/auth/customer/login?a=1 {"document":"y"}` {
		t.Fatalf("body %q", response.Body)
	}
	bad, _ := Handle(context.Background(), echo(), event("%%%", true))
	if bad.StatusCode != http.StatusBadRequest {
		t.Fatalf("undecodable body: %d", bad.StatusCode)
	}
}

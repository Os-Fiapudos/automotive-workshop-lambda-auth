// Package lambdaadapter runs an http.Handler for API Gateway HTTP API events (payload
// format 2.0). It is small enough to own instead of adding a proxy library.
package lambdaadapter

import (
	"bytes"
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/aws/aws-lambda-go/events"
)

// Handle adapts one event to handler and back.
func Handle(ctx context.Context, handler http.Handler, event events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	body := []byte(event.Body)
	if event.IsBase64Encoded {
		decoded, err := base64.StdEncoding.DecodeString(event.Body)
		if err != nil {
			return plain(http.StatusBadRequest, `{"error":{"code":"INVALID_DOCUMENT","message":"undecodable body"}}`), nil
		}
		body = decoded
	}

	target := event.RawPath
	if target == "" {
		target = "/"
	}
	if event.RawQueryString != "" {
		target += "?" + event.RawQueryString
	}
	method := event.RequestContext.HTTP.Method
	if method == "" {
		method = http.MethodGet
	}
	request := httptest.NewRequest(method, target, bytes.NewReader(body)).WithContext(ctx)
	for name, value := range event.Headers {
		request.Header.Set(name, value)
	}
	if event.RequestContext.RequestID != "" && request.Header.Get("X-Correlation-ID") == "" {
		request.Header.Set("X-Correlation-ID", event.RequestContext.RequestID)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	headers := make(map[string]string, len(recorder.Header()))
	for name, values := range recorder.Header() {
		headers[name] = strings.Join(values, ", ")
	}
	return events.APIGatewayV2HTTPResponse{
		StatusCode: recorder.Code,
		Headers:    headers,
		Body:       recorder.Body.String(),
	}, nil
}

func plain(status int, body string) events.APIGatewayV2HTTPResponse {
	return events.APIGatewayV2HTTPResponse{
		StatusCode: status,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       body,
	}
}

// Package httpapi exposes the use case as one http.Handler: POST
// /api/v1/auth/customer/login with {"document": "..."} (specs/cpf-authentication/ in
// automotive-workshop-api). The same handler runs behind API Gateway (cmd/lambda) and as a
// plain server (cmd/local). Errors use the API's {"error": {"code", "message"}} envelope.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Os-Fiapudos/automotive-workshop-lambda-auth/internal/authn"
)

// Path is the route the API Gateway sends to the function.
const Path = "/api/v1/auth/customer/login"

// maxBodyBytes bounds the request: a document is at most a few dozen bytes.
const maxBodyBytes = 1 << 10

// Authenticator is the use case.
type Authenticator interface {
	Login(ctx context.Context, raw string) (authn.Result, error)
}

type loginRequest struct {
	Document string `json:"document"`
}

type loginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

// NewHandler returns the function's handler. logger nil means slog.Default().
func NewHandler(service Authenticator, logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}
	mux := http.NewServeMux()
	mux.HandleFunc(Path, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "use POST")
			return
		}
		var request loginRequest
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
		if err := decoder.Decode(&request); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_DOCUMENT", "body must be {\"document\": \"<CPF or CNPJ>\"}")
			return
		}

		result, err := service.Login(r.Context(), request.Document)
		switch {
		case errors.Is(err, authn.ErrInvalidDocument):
			// The document is never logged (BR5 of specs/observability/ in the API).
			logger.InfoContext(r.Context(), "customer login refused", "event", "customer_login.invalid_document")
			writeError(w, http.StatusBadRequest, "INVALID_DOCUMENT", "document must be a valid CPF or CNPJ")
		case errors.Is(err, authn.ErrUnauthorized):
			logger.InfoContext(r.Context(), "customer login refused", "event", "customer_login.unauthorized")
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid credentials")
		case err != nil:
			logger.ErrorContext(r.Context(), "customer login failed", "event", "customer_login.error", "error", err.Error())
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		default:
			logger.InfoContext(r.Context(), "customer login succeeded", "event", "customer_login.succeeded")
			writeJSON(w, http.StatusOK, loginResponse{AccessToken: result.AccessToken, TokenType: "Bearer", ExpiresIn: result.ExpiresIn})
		}
	})
	return mux
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]map[string]string{"error": {"code": code, "message": message}})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body) // the client went away; nothing to do
}

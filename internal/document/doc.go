// Package document normalizes and validates CPF and CNPJ (numeric and the alphanumeric
// CNPJ format in effect since July 2026).
//
// COPY of automotive-workshop-api/internal/shared/document at commit 4a76d16, kept verbatim
// on purpose (decision D19 of the Phase 3 plan: the function validates exactly like the
// API, with no shared module between the repositories). When the API's package changes,
// copy it again — the tests travel with it.
package document

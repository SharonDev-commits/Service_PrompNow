package domain

import "errors"

// Erros de domínio. A camada HTTP traduz cada um para o status correto,
// sem nunca expor detalhes internos (stack traces, queries) ao cliente.
var (
	ErrNotFound     = errors.New("resource not found")
	ErrForbidden    = errors.New("user does not own this resource")
	ErrInvalidInput = errors.New("invalid input")
	ErrConflict     = errors.New("resource already exists")
	ErrUnauthorized = errors.New("missing or invalid credentials")
)

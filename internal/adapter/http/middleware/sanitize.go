package middleware

import (
	"html"
	"net/http"
)

// Sanitize escapa caracteres HTML em todos os parâmetros de query string,
// mitigando XSS refletido antes que o input alcance a camada de negócio.
// Bodies JSON são validados/sanitizados nos DTOs de cada handler, mais
// próximos do contexto real de uso do dado.
func Sanitize(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		for key, values := range q {
			for i, v := range values {
				values[i] = html.EscapeString(v)
			}
			q[key] = values
		}
		r.URL.RawQuery = q.Encode()
		next.ServeHTTP(w, r)
	})
}

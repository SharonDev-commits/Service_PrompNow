package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const userContextKey contextKey = "auth_claims"

// AuthClaims carrega a identidade extraída do token validado.
type AuthClaims struct {
	UserID   string `json:"sub"`
	TenantID string `json:"tenant_id"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// Authenticate valida o JWT do header "Authorization: Bearer <token>" e
// injeta o AuthClaims no contexto da requisição. Fail-closed: qualquer
// ausência, assinatura inválida ou expiração resulta em 401 antes de
// qualquer handler de negócio ser executado (modelo Zero-Trust).
func Authenticate(secret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			tokenStr, ok := strings.CutPrefix(header, "Bearer ")
			if !ok || tokenStr == "" {
				http.Error(w, `{"error":"missing bearer token"}`, http.StatusUnauthorized)
				return
			}

			claims := &AuthClaims{}
			_, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
				// Restringe explicitamente o algoritmo aceito (mitigação
				// contra ataques de "alg confusion" / alg=none).
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrTokenSignatureInvalid
				}
				return secret, nil
			})
			if err != nil {
				http.Error(w, `{"error":"invalid or expired token"}`, http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), userContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// FromContext recupera as claims autenticadas injetadas por Authenticate.
func FromContext(ctx context.Context) (*AuthClaims, bool) {
	claims, ok := ctx.Value(userContextKey).(*AuthClaims)
	return claims, ok
}

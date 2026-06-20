package middleware

import (
	"fmt"
	"net/http"
	"time"

	"specforge/internal/usecase"
)

// RateLimit implementa janela fixa (fixed window) usando Redis (INCR +
// expiração) como contador distribuído — necessário pois a API pode
// escalar horizontalmente em múltiplas réplicas, e um limitador apenas em
// memória local não protegeria o sistema como um todo.
func RateLimit(cache usecase.CacheRepository, maxRequests int, window time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			identity := clientIdentity(r)
			bucket := time.Now().Unix() / int64(window.Seconds())
			key := fmt.Sprintf("ratelimit:%s:%d", identity, bucket)

			count, err := cache.Incr(r.Context(), key)
			if err == nil && count == 1 {
				_ = cache.Set(r.Context(), key, "1", int(window.Seconds()))
			}
			if err == nil && count > int64(maxRequests) {
				http.Error(w, `{"error":"rate limit exceeded"}`, http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func clientIdentity(r *http.Request) string {
	if claims, ok := FromContext(r.Context()); ok {
		return claims.UserID
	}
	return r.RemoteAddr
}

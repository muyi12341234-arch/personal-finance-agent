package middleware

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/aididalam/llmexpensetracker/internal/transport/http/response"
)

func ShortcutAuth(expectedToken string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			const prefix = "Bearer "

			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, prefix) {
				response.ResError(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			token := strings.TrimSpace(strings.TrimPrefix(header, prefix))
			if expectedToken == "" || token == "" || subtle.ConstantTimeCompare([]byte(token), []byte(expectedToken)) != 1 {
				response.ResError(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}


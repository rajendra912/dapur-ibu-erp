package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/rajendra912/dapur-ibu-erp/internal/service"
)

type authContextKey string

const authClaimsKey authContextKey = "auth_claims"

func authMiddlewareErr(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// GetAuthClaims mengambil data klaim user terautentikasi dari context request.
func GetAuthClaims(ctx context.Context) (*service.AuthClaims, bool) {
	claims, ok := ctx.Value(authClaimsKey).(*service.AuthClaims)
	return claims, ok
}

// RequireRoles memvalidasi header Authorization Bearer token dan memastikan role user diizinkan.
// Signature fungsi ini kompatibel dengan tipe handler.Guard.
func RequireRoles(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]bool, len(roles))
	for _, role := range roles {
		r := strings.ToUpper(strings.TrimSpace(role))
		if r != "" {
			allowed[r] = true
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			if len(authHeader) < 7 || !strings.EqualFold(authHeader[:7], "Bearer ") {
				authMiddlewareErr(w, http.StatusUnauthorized, "Unauthorized: token Bearer wajib disertakan")
				return
			}

			token := strings.TrimSpace(authHeader[7:])
			if token == "" {
				authMiddlewareErr(w, http.StatusUnauthorized, "Unauthorized: token Bearer wajib disertakan")
				return
			}

			claims, err := service.ValidateToken(token)
			if err != nil {
				authMiddlewareErr(w, http.StatusUnauthorized, "Unauthorized: token tidak valid atau sudah kedaluwarsa")
				return
			}

			if len(allowed) > 0 && !allowed[strings.ToUpper(claims.Role)] {
				authMiddlewareErr(w, http.StatusForbidden, "Akses ditolak untuk role Anda")
				return
			}

			ctx := context.WithValue(r.Context(), authClaimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

package middleware

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"autoschool/internal/apperror"
	"autoschool/pkg/jwtutil"
	"autoschool/pkg/response"
)

type ctxKey string

const (
	userIDKey ctxKey = "userID"
	roleKey   ctxKey = "role"
)

// Auth требует заголовок "Authorization: Bearer <token>", проверяет его
// и кладёт id и роль пользователя в контекст запроса.
func Auth(m *jwtutil.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok || raw == "" {
				response.FromError(w, apperror.ErrUnauthorized)
				return
			}
			claims, err := m.Parse(raw)
			if err != nil {
				response.FromError(w, apperror.ErrUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, claims.UserID)
			ctx = context.WithValue(ctx, roleKey, claims.Role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole пускает только перечисленные роли. Ставится ПОСЛЕ Auth. Пригодится дальше.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !slices.Contains(roles, Role(r.Context())) {
				response.FromError(w, apperror.ErrForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func UserID(ctx context.Context) int64 {
	id, _ := ctx.Value(userIDKey).(int64)
	return id
}

func Role(ctx context.Context) string {
	role, _ := ctx.Value(roleKey).(string)
	return role
}

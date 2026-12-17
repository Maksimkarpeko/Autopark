package middleware

import (
	"context"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"autoschool/internal/model"
	"autoschool/internal/repository"
	"autoschool/pkg/jwtutil"
)

// auditWriter перехватывает HTTP-статус ответа. Audit стоит до route-level auth,
// поэтому он видит и ответы об ошибках авторизации (они не попадут в журнал:
// в журнал идут только успешные запросы).
type auditWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (w *auditWriter) WriteHeader(code int) {
	if w.wrote {
		return
	}
	w.status = code
	w.wrote = true
	w.ResponseWriter.WriteHeader(code)
}

func (w *auditWriter) Write(p []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(p)
}

// auditActor достаёт id и роль из токена. Отсутствующий или невалидный токен
// означает анонимного пользователя — middleware не должен из-за этого падать.
func auditActor(r *http.Request, m *jwtutil.Manager) (int64, *string) {
	raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || raw == "" || m == nil {
		return 0, nil
	}
	claims, err := m.Parse(raw)
	if err != nil || claims == nil || claims.UserID <= 0 {
		return 0, nil
	}
	if claims.Role == "" {
		return claims.UserID, nil
	}
	role := claims.Role
	return claims.UserID, &role
}

// auditEntity извлекает entity и entityId из сегментов пути:
// /api/v1/notifications/42/read → entity = "notifications", entityId = 42.
func auditEntity(path string) (*string, *int64) {
	const prefix = "/api/v1/"
	if !strings.HasPrefix(path, prefix) {
		return nil, nil
	}
	parts := strings.Split(strings.Trim(strings.TrimPrefix(path, prefix), "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		return nil, nil
	}
	entity := parts[0]
	var entityID *int64
	for _, part := range parts[1:] {
		if id, err := strconv.ParseInt(part, 10, 64); err == nil && id > 0 {
			entityID = &id
			break
		}
	}
	return &entity, entityID
}

func auditIP(r *http.Request) *string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		ip := strings.TrimSpace(strings.Split(forwarded, ",")[0])
		if ip != "" {
			return &ip
		}
	}
	if real := strings.TrimSpace(r.Header.Get("X-Real-IP")); real != "" {
		return &real
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if host == "" {
		return nil
	}
	return &host
}

// Audit пишет в журнал все успешные (2xx) не-GET-запросы к API, кроме auth и swagger.
// Тела запросов не читаются и не сохраняются (там могут быть пароли).
//
// Ставится в Chain до route-level auth: Chain(mux, Audit(repo, jwt), Logger, CORS).
func Audit(repo repository.IAuditRepo, m *jwtutil.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if repo == nil {
				next.ServeHTTP(w, r)
				return
			}

			aw := &auditWriter{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(aw, r)

			path := r.URL.Path
			shouldLog := r.Method != http.MethodGet && r.Method != http.MethodOptions &&
				strings.HasPrefix(path, "/api/v1/") &&
				!strings.HasPrefix(path, "/api/v1/auth/") &&
				!strings.HasPrefix(path, "/swagger") &&
				aw.status >= 200 && aw.status < 300
			if !shouldLog {
				return
			}

			userID, role := auditActor(r, m)
			entity, entityID := auditEntity(path)
			ip := auditIP(r)
			var actorID *int64
			if userID > 0 {
				actorID = &userID
			}
			entry := model.AuditEntry{
				UserID:    actorID,
				Role:      role,
				Action:    r.Method,
				Entity:    entity,
				EntityID:  entityID,
				Path:      &path,
				Status:    aw.status,
				IP:        ip,
				CreatedAt: time.Now().UTC().Format("2006-01-02 15:04:05"),
			}
			// Пишем вне контекста запроса: если клиент отключился сразу после ответа,
			// запись всё равно должна попасть в журнал.
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if err := repo.Create(ctx, entry); err != nil {
				log.Printf("журнал действий: не удалось записать %s %s: %v", r.Method, path, err)
			}
		})
	}
}

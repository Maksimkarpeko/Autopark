package middleware

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"autoschool/internal/repository"
	"autoschool/pkg/jwtutil"
)

func TestAuditMiddleware(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TABLE audit_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT, user_id INTEGER, role TEXT, action TEXT NOT NULL,
		entity TEXT, entity_id INTEGER, path TEXT, status INTEGER, ip TEXT, details TEXT,
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`); err != nil {
		t.Fatal(err)
	}

	repo := repository.NewAuditRepo(db)
	jwtManager := jwtutil.NewManager("test-secret")
	handler := Audit(repo, jwtManager)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	token, _, err := jwtManager.Generate(42, "admin", time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/42/read", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.RemoteAddr = "192.168.0.5:1234"
	handler.ServeHTTP(httptest.NewRecorder(), req)

	var count int
	if err := db.QueryRow(`SELECT COUNT(1) FROM audit_log`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("ожидали 1 запись, получили %d", count)
	}
	var userID int64
	var role, action, entity, path, ip string
	var entityID int64
	var status int
	var details sql.NullString
	if err := db.QueryRow(`SELECT COALESCE(user_id,0), COALESCE(role,''), action,
		COALESCE(entity,''), COALESCE(entity_id,0), COALESCE(path,''), status,
		COALESCE(ip,''), details FROM audit_log`).Scan(
		&userID, &role, &action, &entity, &entityID, &path, &status, &ip, &details); err != nil {
		t.Fatal(err)
	}
	if userID != 42 || role != "admin" || action != "POST" || entity != "notifications" ||
		entityID != 42 || path != "/api/v1/notifications/42/read" || status != 204 ||
		ip != "192.168.0.5" || details.Valid {
		t.Fatalf("неверная запись: uid=%d role=%s action=%s entity=%s entityID=%d path=%s status=%d ip=%s details=%v",
			userID, role, action, entity, entityID, path, status, ip, details)
	}

	// GET, auth и swagger не попадают в журнал; невалидный токен не роняет middleware,
	// а успешный запрос пишется анонимно.
	for _, tc := range []struct {
		method, path, token string
	}{
		{http.MethodGet, "/api/v1/notifications", token},
		{http.MethodPost, "/api/v1/auth/login", token},
		{http.MethodPost, "/swagger/index.html", token},
		{http.MethodPost, "/api/v1/notifications", "bad-token"},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		if tc.token != "" {
			req.Header.Set("Authorization", "Bearer "+tc.token)
		}
		handler.ServeHTTP(httptest.NewRecorder(), req)
	}
	if err := db.QueryRow(`SELECT COUNT(1) FROM audit_log`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("ожидали 2 записи (вторая — анонимная), получили %d", count)
	}
	var anonymousID sql.NullInt64
	var anonymousRole sql.NullString
	if err := db.QueryRow(`SELECT user_id, role FROM audit_log ORDER BY id DESC LIMIT 1`).Scan(&anonymousID, &anonymousRole); err != nil {
		t.Fatal(err)
	}
	if anonymousID.Valid || anonymousRole.Valid {
		t.Fatalf("анонимная запись: id=%v role=%v", anonymousID, anonymousRole)
	}
}

func TestAuditActorWithoutToken(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications", nil)
	id, role := auditActor(req, jwtutil.NewManager("secret"))
	if id != 0 || role != nil {
		t.Fatalf("анонимный пользователь: id=%d role=%v", id, role)
	}
}

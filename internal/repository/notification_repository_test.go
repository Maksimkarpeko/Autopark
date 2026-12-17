package repository

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "modernc.org/sqlite"

	"autoschool/internal/dto"
	"autoschool/internal/model"
)

func setupNotificationDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })

	if _, err := db.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile("../../migrations/009_notifications_audit.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(string(body)); err != nil {
		t.Fatalf("migration 009: %v", err)
	}
	return db
}

func TestNotificationRepoListAndCounts(t *testing.T) {
	db := setupNotificationDB(t)
	repo := NewNotificationRepo(db)
	ctx := context.Background()

	student := model.RoleStudent
	teacher := model.RoleTeacher
	user2 := int64(2)

	personalID, err := repo.Create(ctx, model.Notification{UserID: ptrInt64(1), Title: "Личное", Body: "Текст", Kind: "info"})
	if err != nil {
		t.Fatal(err)
	}
	broadcastID, err := repo.Create(ctx, model.Notification{Role: &student, Title: "Всем учащимся", Body: "Текст", Kind: "info"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Create(ctx, model.Notification{Role: &teacher, Title: "Преподавателям", Body: "Текст", Kind: "info"}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Create(ctx, model.Notification{UserID: &user2, Title: "Чужое", Body: "Текст", Kind: "info"}); err != nil {
		t.Fatal(err)
	}

	rows, err := repo.ListForUser(ctx, 1, student, false, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("ожидали 2 уведомления для student, получили %d", len(rows))
	}
	for _, n := range rows {
		if n.UserID != nil && *n.UserID != 1 {
			t.Fatalf("попало чужое уведомление: %+v", n)
		}
		if n.Role != nil && *n.Role != student {
			t.Fatalf("попала рассылка другой роли: %+v", n)
		}
	}

	total, err := repo.CountForUserFiltered(ctx, 1, student, false)
	if err != nil || total != 2 {
		t.Fatalf("total = %d, err = %v", total, err)
	}
	unread, err := repo.CountForUser(ctx, 1, student)
	if err != nil || unread != 2 {
		t.Fatalf("unread = %d, err = %v", unread, err)
	}

	// Пagination: вторая страница пустая, размер ограничен.
	page2, err := repo.ListForUser(ctx, 1, student, false, 2, 1)
	if err != nil || len(page2) != 1 {
		t.Fatalf("page2 = %d, err = %v", len(page2), err)
	}

	// MarkRead: персональное и рассылка своей роли.
	if err := repo.MarkRead(ctx, personalID, 1); err != nil {
		t.Fatal(err)
	}
	if err := repo.MarkRead(ctx, broadcastID, 1); err != nil {
		t.Fatal(err)
	}
	unread, err = repo.CountForUser(ctx, 1, student)
	if err != nil || unread != 0 {
		t.Fatalf("после прочтения unread = %d, err = %v", unread, err)
	}
	n, err := repo.Get(ctx, personalID)
	if err != nil || !n.IsRead || n.ReadAt == nil {
		t.Fatalf("прочитанное уведомление: %+v, err = %v", n, err)
	}

	// Чужое персональное уведомление не отмечается.
	if err := repo.MarkRead(ctx, personalID, 2); err == nil {
		t.Fatal("ожидали ошибку при попытке отметить чужое уведомление")
	}
	if _, err := repo.Get(ctx, 999); err == nil {
		t.Fatal("ожидали NOT_FOUND для неизвестного id")
	}

	// MarkAllRead закрывает и рассылки без роли.
	if _, err := repo.Create(ctx, model.Notification{Title: "Всем", Body: "Текст", Kind: "info"}); err != nil {
		t.Fatal(err)
	}
	if err := repo.MarkAllRead(ctx, 1, student); err != nil {
		t.Fatal(err)
	}
	unread, err = repo.CountForUser(ctx, 1, student)
	if err != nil || unread != 0 {
		t.Fatalf("после read-all unread = %d, err = %v", unread, err)
	}
}

func TestAuditRepoCRUDAndFilters(t *testing.T) {
	db := setupNotificationDB(t)
	repo := NewAuditRepo(db)
	ctx := context.Background()

	entity := "notifications"
	actor := int64(7)
	for i, status := range []int{201, 204, 400} {
		if err := repo.Create(ctx, model.AuditEntry{
			UserID: &actor, Role: ptrString("admin"), Action: "POST", Entity: &entity,
			EntityID: ptrInt64(int64(i + 1)), Path: ptrString("/api/v1/notifications"),
			Status: status, IP: ptrString("127.0.0.1"),
			CreatedAt: "2026-01-02 10:00:00",
		}); err != nil {
			t.Fatal(err)
		}
	}

	all, err := repo.List(ctx, dto.AuditListQuery{Page: 1, PageSize: 10})
	if err != nil || len(all) != 3 {
		t.Fatalf("list = %d, err = %v", len(all), err)
	}
	filtered, err := repo.List(ctx, dto.AuditListQuery{ActorID: 7, Entity: "notifications", From: "2026-01-01", To: "2026-01-02", Page: 1, PageSize: 10})
	if err != nil || len(filtered) != 3 {
		t.Fatalf("filtered list = %d, err = %v", len(filtered), err)
	}
	total, err := repo.Count(ctx, dto.AuditListQuery{Action: "POST"})
	if err != nil || total != 3 {
		t.Fatalf("count = %d, err = %v", total, err)
	}
	got, err := repo.Get(ctx, all[0].ID)
	if err != nil || got.Status == 0 {
		t.Fatalf("get: %+v, err = %v", got, err)
	}
	if _, err := repo.Get(ctx, 999); err == nil {
		t.Fatal("ожидали NOT_FOUND")
	}
}

func ptrInt64(v int64) *int64    { return &v }
func ptrString(v string) *string { return &v }

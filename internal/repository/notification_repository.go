package repository

import (
	"context"
	"database/sql"
	"errors"

	"autoschool/internal/apperror"
	"autoschool/internal/model"
)

// INotificationRepo — хранилище уведомлений.
//
// Видимость уведомления пользователю: либо оно персональное (user_id = его id),
// либо это рассылка (user_id NULL) и её role совпадает с ролью пользователя
// (role NULL означает рассылку всем).
type INotificationRepo interface {
	Create(ctx context.Context, n model.Notification) (int64, error)
	ListForUser(ctx context.Context, userID int64, role string, unreadOnly bool, page, size int) ([]model.Notification, error)
	CountForUser(ctx context.Context, userID int64, role string) (int, error)
	// CountForUserFiltered считает всё, что попадает в выборку ListForUser
	// (с учётом unreadOnly) — нужен для поля total в ответе со списком.
	CountForUserFiltered(ctx context.Context, userID int64, role string, unreadOnly bool) (int, error)
	Get(ctx context.Context, id int64) (*model.Notification, error)
	MarkRead(ctx context.Context, id, userID int64) error
	MarkAllRead(ctx context.Context, userID int64, role string) error
}

type notificationRepo struct {
	db *sql.DB
}

func NewNotificationRepo(db *sql.DB) INotificationRepo {
	return &notificationRepo{db: db}
}

const notificationSelect = `
SELECT id, user_id, role, title, body, kind, is_read, created_at, read_at
FROM notifications`

// notificationVisible — общее условие видимости для списка и счётчиков.
const notificationVisible = `(user_id = @uid OR (user_id IS NULL AND (role IS NULL OR role = @role)))`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanNotification(sc rowScanner) (model.Notification, error) {
	var n model.Notification
	err := sc.Scan(&n.ID, &n.UserID, &n.Role, &n.Title, &n.Body, &n.Kind, &n.IsRead, &n.CreatedAt, &n.ReadAt)
	return n, err
}

func notificationPageArgs(userID int64, role string, unreadOnly bool, page, size int) []any {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	return []any{
		sql.Named("uid", userID),
		sql.Named("role", role),
		sql.Named("unread", unreadOnly),
		sql.Named("lim", size),
		sql.Named("off", (page-1)*size),
	}
}

func (r *notificationRepo) Create(ctx context.Context, n model.Notification) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
INSERT INTO notifications (user_id, role, title, body, kind)
VALUES (?, ?, ?, ?, ?)`, n.UserID, n.Role, n.Title, n.Body, n.Kind)
	if err != nil {
		return 0, mapUnique(err)
	}
	return res.LastInsertId()
}

func (r *notificationRepo) ListForUser(ctx context.Context, userID int64, role string, unreadOnly bool, page, size int) ([]model.Notification, error) {
	args := notificationPageArgs(userID, role, unreadOnly, page, size)
	rows, err := r.db.QueryContext(ctx, notificationSelect+`
WHERE `+notificationVisible+`
  AND (@unread = 0 OR is_read = 0)
ORDER BY created_at DESC, id DESC
LIMIT @lim OFFSET @off`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Notification
	for rows.Next() {
		n, err := scanNotification(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (r *notificationRepo) CountForUser(ctx context.Context, userID int64, role string) (int, error) {
	return r.CountForUserFiltered(ctx, userID, role, true)
}

func (r *notificationRepo) CountForUserFiltered(ctx context.Context, userID int64, role string, unreadOnly bool) (int, error) {
	var total int
	err := r.db.QueryRowContext(ctx, `
SELECT COUNT(1) FROM notifications
WHERE `+notificationVisible+`
  AND (@unread = 0 OR is_read = 0)`,
		sql.Named("uid", userID), sql.Named("role", role), sql.Named("unread", unreadOnly)).Scan(&total)
	return total, err
}

func (r *notificationRepo) Get(ctx context.Context, id int64) (*model.Notification, error) {
	n, err := scanNotification(r.db.QueryRowContext(ctx, notificationSelect+` WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &n, nil
}

// MarkRead отмечает прочитанным только уведомление, адресованное этому пользователю
// или рассылку (user_id NULL). Проверку роли делает сервис до вызова метода.
func (r *notificationRepo) MarkRead(ctx context.Context, id, userID int64) error {
	res, err := r.db.ExecContext(ctx, `
UPDATE notifications SET is_read = 1, read_at = CURRENT_TIMESTAMP
WHERE id = ? AND (user_id = ? OR user_id IS NULL)`, id, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

func (r *notificationRepo) MarkAllRead(ctx context.Context, userID int64, role string) error {
	_, err := r.db.ExecContext(ctx, `
UPDATE notifications SET is_read = 1, read_at = CURRENT_TIMESTAMP
WHERE is_read = 0 AND `+notificationVisible,
		sql.Named("uid", userID), sql.Named("role", role))
	return err
}

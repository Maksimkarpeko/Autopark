package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"autoschool/internal/apperror"
	"autoschool/internal/dto"
	"autoschool/internal/model"
)

// IAuditRepo — хранилище журнала действий.
type IAuditRepo interface {
	Create(ctx context.Context, e model.AuditEntry) error
	List(ctx context.Context, filter dto.AuditListQuery) ([]model.AuditEntry, error)
	Count(ctx context.Context, filter dto.AuditListQuery) (int, error)
	Get(ctx context.Context, id int64) (*model.AuditEntry, error)
}

type auditRepo struct {
	db *sql.DB
}

func NewAuditRepo(db *sql.DB) IAuditRepo {
	return &auditRepo{db: db}
}

const auditSelect = `
SELECT id, user_id, role, action, entity, entity_id, path, status, ip, details, created_at
FROM audit_log`

func scanAudit(sc rowScanner) (model.AuditEntry, error) {
	var e model.AuditEntry
	err := sc.Scan(&e.ID, &e.UserID, &e.Role, &e.Action, &e.Entity, &e.EntityID,
		&e.Path, &e.Status, &e.IP, &e.Details, &e.CreatedAt)
	return e, err
}

// auditEndOfDay: фильтр "to" может быть как датой (ГГГГ-ММ-ДД), так и полной меткой времени.
// Дату расширяем до конца дня, чтобы не потерять записи за этот день.
func auditEndOfDay(to string) string {
	if len(to) == 10 {
		return to + " 23:59:59"
	}
	return to
}

// auditWhere собирает фильтр журнала. Значения передаются параметрами,
// поэтому строки из query не могут изменить SQL.
func auditWhere(filter dto.AuditListQuery) (string, []any) {
	parts := []string{"1 = 1"}
	var args []any
	if filter.ActorID > 0 {
		parts = append(parts, "user_id = ?")
		args = append(args, filter.ActorID)
	}
	if filter.Action != "" {
		parts = append(parts, "action = ?")
		args = append(args, filter.Action)
	}
	if filter.Entity != "" {
		parts = append(parts, "entity = ?")
		args = append(args, filter.Entity)
	}
	if filter.From != "" {
		parts = append(parts, "created_at >= ?")
		args = append(args, filter.From)
	}
	if filter.To != "" {
		parts = append(parts, "created_at <= ?")
		args = append(args, auditEndOfDay(filter.To))
	}
	return strings.Join(parts, " AND "), args
}

func (r *auditRepo) Create(ctx context.Context, e model.AuditEntry) error {
	_, err := r.db.ExecContext(ctx, `
INSERT INTO audit_log (user_id, role, action, entity, entity_id, path, status, ip, details, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, COALESCE(NULLIF(?, ''), CURRENT_TIMESTAMP))`,
		e.UserID, e.Role, e.Action, e.Entity, e.EntityID, e.Path, e.Status, e.IP, e.Details, e.CreatedAt)
	return err
}

func (r *auditRepo) List(ctx context.Context, filter dto.AuditListQuery) ([]model.AuditEntry, error) {
	where, args := auditWhere(filter)
	page, size := filter.Page, filter.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	args = append(args, size, (page-1)*size)

	rows, err := r.db.QueryContext(ctx, auditSelect+`
WHERE `+where+`
ORDER BY created_at DESC, id DESC
LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.AuditEntry
	for rows.Next() {
		e, err := scanAudit(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *auditRepo) Count(ctx context.Context, filter dto.AuditListQuery) (int, error) {
	where, args := auditWhere(filter)
	var total int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM audit_log WHERE `+where, args...).Scan(&total)
	return total, err
}

func (r *auditRepo) Get(ctx context.Context, id int64) (*model.AuditEntry, error) {
	e, err := scanAudit(r.db.QueryRowContext(ctx, auditSelect+` WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

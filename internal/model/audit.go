package model

// AuditEntry — одна запись журнала действий.
// user_id и role nil означают, что запрос был анонимным (токена не было или он невалиден).
type AuditEntry struct {
	ID        int64
	UserID    *int64
	Role      *string
	Action    string
	Entity    *string
	EntityID  *int64
	Path      *string
	Status    int
	IP        *string
	Details   *string
	CreatedAt string
}

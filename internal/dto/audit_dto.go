package dto

// AuditListQuery — фильтры GET /api/v1/audit-log.
// From и To — даты в формате ГГГГ-ММ-ДД (либо полная метка времени).
type AuditListQuery struct {
	ActorID  int64
	Action   string
	Entity   string
	From     string
	To       string
	Page     int
	PageSize int
}

type AuditResponse struct {
	ID        int64   `json:"id"`
	UserID    *int64  `json:"userId"`
	Role      *string `json:"role"`
	Action    string  `json:"action"`
	Entity    *string `json:"entity"`
	EntityID  *int64  `json:"entityId"`
	Path      *string `json:"path"`
	Status    int     `json:"status"`
	IP        *string `json:"ip"`
	Details   *string `json:"details"`
	CreatedAt string  `json:"createdAt"`
}

// AuditPage — ответ журнала действий с пагинацией.
type AuditPage struct {
	Items    []AuditResponse `json:"items"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"pageSize"`
}

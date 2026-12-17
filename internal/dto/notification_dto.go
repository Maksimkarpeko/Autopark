package dto

// CreateNotificationRequest — POST /api/v1/notifications (только admin/hr).
// Должен быть указан либо userId (персональное), либо role (рассылка по роли).
type CreateNotificationRequest struct {
	UserID *int64 `json:"userId"`
	Role   string `json:"role"`
	Title  string `json:"title"`
	Body   string `json:"body"`
	Kind   string `json:"kind"`
}

// NotificationListQuery — параметры GET /api/v1/notifications.
type NotificationListQuery struct {
	UnreadOnly bool
	Page       int
	PageSize   int
}

type NotificationResponse struct {
	ID        int64   `json:"id"`
	UserID    *int64  `json:"userId"`
	Role      *string `json:"role"`
	Title     string  `json:"title"`
	Body      string  `json:"body"`
	Kind      string  `json:"kind"`
	IsRead    bool    `json:"isRead"`
	CreatedAt string  `json:"createdAt"`
	ReadAt    *string `json:"readAt"`
}

// NotificationPage — ответ списка уведомлений с пагинацией.
type NotificationPage struct {
	Items    []NotificationResponse `json:"items"`
	Total    int                    `json:"total"`
	Page     int                    `json:"page"`
	PageSize int                    `json:"pageSize"`
}

type UnreadCountResponse struct {
	Count int `json:"count"`
}

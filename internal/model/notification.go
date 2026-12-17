package model

// Notification — уведомление пользователя.
// user_id != nil — персональное; иначе это рассылка, адресованная роли role
// (role == nil — рассылка всем).
type Notification struct {
	ID        int64
	UserID    *int64
	Role      *string
	Title     string
	Body      string
	Kind      string
	IsRead    bool
	CreatedAt string
	ReadAt    *string
}

package model

const (
	RoleStudent    = "student"
	RoleTeacher    = "teacher"
	RoleInstructor = "instructor"
	RoleAdmin      = "admin"
	RoleHR         = "hr"
	RoleMechanic   = "mechanic"
	UserActive     = "active"
	UserBlocked    = "blocked"
)

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	Role         string
	Status       string
	StudentID    *int64
	EmployeeID   *int64
	CreatedAt    string
}

// UserWithName — пользователь + ФИО из связанной карточки (учащегося или сотрудника).
type UserWithName struct {
	User
	LastName   string
	FirstName  string
	MiddleName *string
}

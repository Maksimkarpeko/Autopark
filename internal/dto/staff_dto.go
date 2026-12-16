package dto

// Личные данные сотрудника: используются и при создании, и при редактировании.
type EmployeeRequest struct {
	LastName        string `json:"lastName"`
	FirstName       string `json:"firstName"`
	MiddleName      string `json:"middleName"`
	Phone           string `json:"phone"`
	ExperienceYears *int   `json:"experienceYears"`
	Classroom       string `json:"classroom"`
}

type AccountRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// POST /employees: данные + должность + (необязательно) сразу учётная запись.
// Встроенная структура в JSON «разворачивается»: поля идут на одном уровне.
type CreateEmployeeRequest struct {
	EmployeeRequest
	Position string          `json:"position"`
	Account  *AccountRequest `json:"account"`
}

// PUT /employees/{id}/assignment — «изменить должность и статус»
type AssignmentRequest struct {
	Position string `json:"position"`
	Status   string `json:"status"` // active | dismissed
}

type StaffListQuery struct {
	Search   string
	Position string
	Status   string
	Page     int
	PageSize int
}

type EmployeeAccount struct {
	Email  string `json:"email"`
	Status string `json:"status"` // active | blocked
}

type EmployeeResponse struct {
	ID              int64            `json:"id"`
	LastName        string           `json:"lastName"`
	FirstName       string           `json:"firstName"`
	MiddleName      *string          `json:"middleName"`
	FullName        string           `json:"fullName"`
	ShortName       string           `json:"shortName"`
	Position        string           `json:"position"`
	Status          string           `json:"status"`
	Phone           *string          `json:"phone"`
	ExperienceYears *int             `json:"experienceYears"`
	Classroom       *string          `json:"classroom"`
	Account         *EmployeeAccount `json:"account"` // null — учётной записи нет
}

// Общий вид ответа для всех списков в системе
type EmployeeListResponse struct {
	Items    []EmployeeResponse `json:"items"`
	Total    int                `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"pageSize"`
}

type StructureItem struct {
	Position  string `json:"position"`
	Active    int    `json:"active"`
	Dismissed int    `json:"dismissed"`
}

type StructureResponse struct {
	TotalActive    int             `json:"totalActive"`
	TotalDismissed int             `json:"totalDismissed"`
	Items          []StructureItem `json:"items"`
}

package model

const (
	EmployeeActive    = "active"
	EmployeeDismissed = "dismissed"
)

type Employee struct {
	ID              int64
	LastName        string
	FirstName       string
	MiddleName      *string
	Position        string
	Status          string
	Phone           *string
	ExperienceYears *int
	Classroom       *string
}

// EmployeeRow — сотрудник вместе с данными его учётной записи (если она есть).
type EmployeeRow struct {
	Employee
	AccountID     *int64
	AccountEmail  *string
	AccountStatus *string
}

// StructureRow — «штатная структура»: сколько людей на каждой должности.
type StructureRow struct {
	Position  string
	Active    int
	Dismissed int
}

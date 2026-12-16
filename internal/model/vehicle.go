package model

type Vehicle struct {
	ID           int64
	EmployeeID   *int64 // закреплённый инструктор
	Brand        string
	Model        string
	Plate        string
	Year         *int
	Transmission string // manual | auto
	Category     string
	Note         *string
	Status       string // active | maintenance | retired
}

type VehicleRow struct {
	Vehicle
	InstructorLast   *string
	InstructorFirst  *string
	InstructorMiddle *string
	LastService      *string // дата последнего ТО
	NextServiceDue   *string // срок следующего ТО
}

type Maintenance struct {
	ID          int64
	VehicleID   int64
	Kind        string
	PerformedAt string
	NextDueAt   *string
	Mileage     *int
	Note        *string
	EmployeeID  *int64
}

type MaintenanceRow struct {
	Maintenance
	PerformerLast   *string
	PerformerFirst  *string
	PerformerMiddle *string
}

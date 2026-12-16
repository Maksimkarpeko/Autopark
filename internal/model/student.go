package model

const (
	StatusNew       = "new"
	StatusStudying  = "studying"
	StatusGraduated = "graduated"
	StatusExpelled  = "expelled"
)

type Student struct {
	ID                 int64
	GroupID            *int64
	InstructorID       *int64
	VehicleID          *int64
	LastName           string
	FirstName          string
	MiddleName         *string
	BirthDate          *string // 'YYYY-MM-DD'
	Phone              *string
	Email              *string
	Address            *string
	Status             string
	RegisteredAt       string
	AdmissionConfirmed bool
}

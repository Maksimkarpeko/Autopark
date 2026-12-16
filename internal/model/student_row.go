package model

// StudentRow — учащийся + связанные данные (группа, инструктор, автомобиль, договор, учётка).
type StudentRow struct {
	Student
	GroupName        *string
	InstructorLast   *string
	InstructorFirst  *string
	InstructorMiddle *string
	VehicleBrand     *string
	VehicleModel     *string
	VehiclePlate     *string
	ContractNumber   *string // последний договор
	AccountEmail     *string
	AccountStatus    *string
}

// Enrollment — «зачисление»: куда определён учащийся и в каком он статусе.
type Enrollment struct {
	GroupID            *int64
	InstructorID       *int64
	VehicleID          *int64
	Status             string
	AdmissionConfirmed bool
}

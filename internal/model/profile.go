package model

// StudentProfileRow — одна плоская строка результата большого JOIN-запроса.
// Указатель = в базе может быть NULL (например, у нового учащегося ещё нет группы).
type StudentProfileRow struct {
	StudentID  int64
	LastName   string
	FirstName  string
	MiddleName *string
	BirthDate  *string
	Phone      *string
	Email      *string
	Address    *string
	Status     string

	TheoryDone  int
	DrivingDone int

	// группа
	GroupName    *string
	Branch       *string
	Category     *string
	StudyForm    *string
	PlannedEnd   *string
	TheoryTotal  *int
	DrivingTotal *int

	// преподаватель теории (через группу)
	TeacherLast   *string
	TeacherFirst  *string
	TeacherMiddle *string
	TeacherRoom   *string

	// инструктор по вождению
	InstrLast       *string
	InstrFirst      *string
	InstrMiddle     *string
	InstrExperience *int

	// автомобиль
	VehicleBrand        *string
	VehicleModel        *string
	VehiclePlate        *string
	VehicleTransmission *string
	VehicleNote         *string

	// учебная площадка
	SiteName    *string
	SiteAddress *string

	// последний договор
	ContractNumber   *string
	ContractSignedAt *string
	ArchiveNumber    *string
	PDNConsent       *bool
}

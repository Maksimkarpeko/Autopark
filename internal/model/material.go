package model

// Material — материал на складе.
type Material struct {
	ID       int64
	Name     string
	Unit     string
	Stock    float64
	MinStock float64
	Note     *string
}

// MaterialRow — материал плюс суммарный расход за всё время.
type MaterialRow struct {
	Material
	UsedTotal float64
}

// MaterialUsage — одна запись списания материала.
type MaterialUsage struct {
	ID         int64
	MaterialID int64
	VehicleID  *int64 // может быть пусто: механик списывает без привязки к автомобилю
	EmployeeID *int64 // кто списал (карточка сотрудника)
	Amount     float64
	Note       *string
	UsedAt     string // 'YYYY-MM-DD'
	CreatedAt  string
}

// MaterialUsageRow — списание вместе с названиями связанных записей.
type MaterialUsageRow struct {
	MaterialUsage
	MaterialName   string
	VehiclePlate   *string
	EmployeeLast   *string
	EmployeeFirst  *string
	EmployeeMiddle *string
}

// MaterialReportRow — агрегат материала за период (stock — текущий остаток = ending balance).
type MaterialReportRow struct {
	MaterialID int64
	Name       string
	Unit       string
	Stock      float64
	MinStock   float64
	Used       float64
}

// VehicleUtilizationRow — загрузка автомобиля по практическим занятиям за период.
type VehicleUtilizationRow struct {
	VehicleID        int64
	Plate            string
	Brand            string
	Model            string
	Status           string
	InstructorLast   *string
	InstructorFirst  *string
	InstructorMiddle *string
	LessonsCount     int
	PlannedHours     float64
	DoneHours        float64
}

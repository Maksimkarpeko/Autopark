package dto

// ---------- Материалы ----------

type MaterialListQuery struct {
	Search   string
	Page     int
	PageSize int
}

type MaterialRequest struct {
	Name     string  `json:"name"`
	Unit     string  `json:"unit"`
	Stock    float64 `json:"stock"`
	MinStock float64 `json:"minStock"`
	Note     string  `json:"note"`
}

type MaterialResponse struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Unit      string  `json:"unit"`
	Stock     float64 `json:"stock"`
	MinStock  float64 `json:"minStock"`
	Note      *string `json:"note"`
	LowStock  bool    `json:"lowStock"`  // stock < minStock
	UsedTotal float64 `json:"usedTotal"` // расход за всё время
}

type MaterialPage struct {
	Items    []MaterialResponse `json:"items"`
	Total    int                `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"pageSize"`
}

// ---------- Расход материалов ----------

type MaterialUsageQuery struct {
	From       string
	To         string
	MaterialID int64
	VehicleID  int64
	Page       int
	PageSize   int
}

type MaterialUsageRequest struct {
	MaterialID int64   `json:"materialId"`
	VehicleID  *int64  `json:"vehicleId"`
	Amount     float64 `json:"amount"`
	Note       string  `json:"note"`
	UsedAt     string  `json:"usedAt"` // ГГГГ-ММ-ДД; пусто — сегодня
}

type MaterialUsageResponse struct {
	ID           int64   `json:"id"`
	MaterialID   int64   `json:"materialId"`
	MaterialName string  `json:"materialName"`
	VehicleID    *int64  `json:"vehicleId"`
	VehiclePlate *string `json:"vehiclePlate"`
	EmployeeID   *int64  `json:"employeeId"`
	EmployeeName *string `json:"employeeName"`
	Amount       float64 `json:"amount"`
	Note         *string `json:"note"`
	UsedAt       string  `json:"usedAt"`
	CreatedAt    string  `json:"createdAt"`
}

type MaterialUsagePage struct {
	Items    []MaterialUsageResponse `json:"items"`
	Total    int                     `json:"total"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"pageSize"`
}

// ---------- Отчёты ----------

type MaterialReportItem struct {
	MaterialID     int64   `json:"materialId"`
	Name           string  `json:"name"`
	Unit           string  `json:"unit"`
	OpeningBalance float64 `json:"openingBalance"` // endingBalance + used
	Used           float64 `json:"used"`
	EndingBalance  float64 `json:"endingBalance"` // текущий остаток на складе
	MinStock       float64 `json:"minStock"`
}

type MaterialReportResponse struct {
	From      string               `json:"from"`
	To        string               `json:"to"`
	Items     []MaterialReportItem `json:"items"`
	TotalUsed float64              `json:"totalUsed"`
}

type VehicleUtilizationItem struct {
	VehicleID      int64   `json:"vehicleId"`
	Plate          string  `json:"plate"`
	Model          string  `json:"model"`
	Status         string  `json:"status"`
	InstructorName *string `json:"instructorName"`
	LessonsCount   int     `json:"lessonsCount"`
	PlannedHours   float64 `json:"plannedHours"`
	DoneHours      float64 `json:"doneHours"`
	UsagePercent   int     `json:"usagePercent"` // запланированные часы / ёмкость периода * 100
	Available      bool    `json:"available"`    // status == 'active'
}

type VehicleUtilizationResponse struct {
	From  string                   `json:"from"`
	To    string                   `json:"to"`
	Items []VehicleUtilizationItem `json:"items"`
}

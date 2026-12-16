package dto

// ---------- Автомобили ----------

type VehicleRequest struct {
	Brand        string `json:"brand"`
	Model        string `json:"model"`
	Plate        string `json:"plate"`
	Year         *int   `json:"year"`
	Transmission string `json:"transmission"` // manual | auto
	Category     string `json:"category"`
	Note         string `json:"note"`
	InstructorID *int64 `json:"instructorId"`
}

type VehicleStatusRequest struct {
	Status string `json:"status"` // active | maintenance | retired
}

type VehicleListQuery struct {
	Search       string
	Status       string
	Transmission string
	InstructorID int64
	Page         int
	PageSize     int
}

type VehicleResponse struct {
	ID             int64        `json:"id"`
	Brand          string       `json:"brand"`
	Model          string       `json:"model"`
	Title          string       `json:"title"` // «Hyundai Solaris»
	Plate          string       `json:"plate"`
	Year           *int         `json:"year"`
	Transmission   string       `json:"transmission"`
	Category       string       `json:"category"`
	Note           *string      `json:"note"`
	Status         string       `json:"status"`
	Instructor     *RefResponse `json:"instructor"`
	LastService    *string      `json:"lastService"`
	NextServiceDue *string      `json:"nextServiceDue"`
	ServiceOverdue bool         `json:"serviceOverdue"` // срок следующего ТО уже прошёл
}

// ---------- Техобслуживание ----------

type MaintenanceRequest struct {
	Kind        string `json:"kind"`
	PerformedAt string `json:"performedAt"`
	NextDueAt   string `json:"nextDueAt"`
	Mileage     *int   `json:"mileage"`
	Note        string `json:"note"`
}

type MaintenanceResponse struct {
	ID          int64        `json:"id"`
	VehicleID   int64        `json:"vehicleId"`
	Kind        string       `json:"kind"`
	PerformedAt string       `json:"performedAt"`
	NextDueAt   *string      `json:"nextDueAt"`
	Mileage     *int         `json:"mileage"`
	Note        *string      `json:"note"`
	PerformedBy *RefResponse `json:"performedBy"`
}

// ---------- Площадки ----------

type SiteRequest struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

type SiteResponse struct {
	ID      int64   `json:"id"`
	Name    string  `json:"name"`
	Address *string `json:"address"`
}

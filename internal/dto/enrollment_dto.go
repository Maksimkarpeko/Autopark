package dto

// Page — общий вид любого списка с пагинацией.
type Page[T any] struct {
	Items    []T `json:"items"`
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

type AccountInfo = EmployeeAccount // {email, status}: общий вид учётной записи

type RefResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type VehicleRef struct {
	ID    int64  `json:"id"`
	Model string `json:"model"`
	Plate string `json:"plate"`
}

// ---------- Учащиеся ----------

type StudentRequest struct {
	LastName   string `json:"lastName"`
	FirstName  string `json:"firstName"`
	MiddleName string `json:"middleName"`
	BirthDate  string `json:"birthDate"` // ГГГГ-ММ-ДД
	Phone      string `json:"phone"`
	Email      string `json:"email"`
	Address    string `json:"address"`
}

type CreateStudentRequest struct {
	StudentRequest
	GroupID *int64          `json:"groupId"`
	Account *AccountRequest `json:"account"`
}

// PUT /students/{id}/enrollment — «зачисление»; поля передаются целиком, null снимает назначение
type EnrollmentRequest struct {
	GroupID            *int64 `json:"groupId"`
	InstructorID       *int64 `json:"instructorId"`
	VehicleID          *int64 `json:"vehicleId"`
	Status             string `json:"status"` // new | studying | graduated | expelled
	AdmissionConfirmed bool   `json:"admissionConfirmed"`
}

type StudentListQuery struct {
	Search   string
	Status   string
	GroupID  int64
	Page     int
	PageSize int
}

type StudentResponse struct {
	ID                 int64        `json:"id"`
	LastName           string       `json:"lastName"`
	FirstName          string       `json:"firstName"`
	MiddleName         *string      `json:"middleName"`
	FullName           string       `json:"fullName"`
	ShortName          string       `json:"shortName"`
	BirthDate          *string      `json:"birthDate"`
	Age                *int         `json:"age"`
	Phone              *string      `json:"phone"`
	Email              *string      `json:"email"`
	Address            *string      `json:"address"`
	Status             string       `json:"status"`
	AdmissionConfirmed bool         `json:"admissionConfirmed"`
	RegisteredAt       string       `json:"registeredAt"`
	ContractNumber     *string      `json:"contractNumber"`
	Group              *RefResponse `json:"group"`
	Instructor         *RefResponse `json:"instructor"`
	Vehicle            *VehicleRef  `json:"vehicle"`
	Account            *AccountInfo `json:"account"`
}

// ---------- Документы ----------

type DocumentRequest struct {
	Type       string `json:"type"` // passport | medical | other
	Number     string `json:"number"`
	IssuedAt   string `json:"issuedAt"`
	IssuedBy   string `json:"issuedBy"`
	ValidUntil string `json:"validUntil"`
}

// ---------- Группы ----------

type GroupRequest struct {
	Name              string `json:"name"`
	Branch            string `json:"branch"`
	Category          string `json:"category"`  // A | B | C | D
	StudyForm         string `json:"studyForm"` // day | evening | weekend
	Status            string `json:"status"`    // studying | exam_prep | finished
	StartDate         string `json:"startDate"`
	PlannedEndDate    string `json:"plannedEndDate"`
	TheoryHoursTotal  int    `json:"theoryHoursTotal"`
	DrivingHoursTotal int    `json:"drivingHoursTotal"`
	TeacherID         *int64 `json:"teacherId"`
	SiteID            *int64 `json:"siteId"`
}

type GroupListQuery struct {
	Search    string
	Status    string
	TeacherID int64
	Page      int
	PageSize  int
}

type GroupProgress struct {
	TheoryHoursDone  int `json:"theoryHoursDone"`
	TheoryHoursTotal int `json:"theoryHoursTotal"`
	TheoryPercent    int `json:"theoryPercent"`
}

type GroupResponse struct {
	ID                int64         `json:"id"`
	Name              string        `json:"name"`
	Branch            *string       `json:"branch"`
	Category          string        `json:"category"`
	StudyForm         string        `json:"studyForm"`
	Status            string        `json:"status"`
	StartDate         string        `json:"startDate"`
	PlannedEndDate    *string       `json:"plannedEndDate"`
	TheoryHoursTotal  int           `json:"theoryHoursTotal"`
	DrivingHoursTotal int           `json:"drivingHoursTotal"`
	Teacher           *RefResponse  `json:"teacher"`
	Site              *RefResponse  `json:"site"`
	StudentsCount     int           `json:"studentsCount"`
	Progress          GroupProgress `json:"progress"`
	AvgAttendance     *float64      `json:"avgAttendance"` // %, null — отметок ещё нет
}

// ---------- Договоры ----------

type ContractRequest struct {
	Number             string  `json:"number"`
	SignedAt           string  `json:"signedAt"`
	Price              float64 `json:"price"`
	Status             string  `json:"status"` // active | completed | terminated
	Note               string  `json:"note"`
	ArchiveNumber      string  `json:"archiveNumber"`
	PDNConsentReceived bool    `json:"pdnConsentReceived"`
}

type ContractResponse struct {
	ID                 int64   `json:"id"`
	StudentID          int64   `json:"studentId"`
	Number             string  `json:"number"`
	SignedAt           string  `json:"signedAt"`
	Price              float64 `json:"price"`
	Status             string  `json:"status"`
	Note               *string `json:"note"`
	ArchiveNumber      *string `json:"archiveNumber"`
	PDNConsentReceived bool    `json:"pdnConsentReceived"`
}

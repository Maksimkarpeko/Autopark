package dto

// StudentProfileResponse повторяет структуру экрана «Профиль».
// Указатели дают null в JSON, когда данных ещё нет (например, учащемуся не назначена группа).
type StudentProfileResponse struct {
	Card     ProfileCard     `json:"card"`
	Progress ProfileProgress `json:"progress"`
	Personal ProfilePersonal `json:"personal"`
	Training ProfileTraining `json:"training"`
}

// Верхняя карточка со статусом
type ProfileCard struct {
	FullName       string  `json:"fullName"`
	Branch         *string `json:"branch"`
	ContractNumber *string `json:"contractNumber"`
	Group          *string `json:"group"`
	Transmission   *string `json:"transmission"` // manual | auto
	Status         string  `json:"status"`       // new | studying | graduated | expelled
	PlannedEndDate *string `json:"plannedEndDate"`
}

// Тёмная карточка «Прохождение программы»
type ProfileProgress struct {
	Percent      int `json:"percent"`
	TheoryDone   int `json:"theoryDone"`
	TheoryTotal  int `json:"theoryTotal"`
	DrivingDone  int `json:"drivingDone"`
	DrivingTotal int `json:"drivingTotal"`
}

// Блок 1. Основные сведения
type ProfilePersonal struct {
	FullName  string       `json:"fullName"`
	BirthDate *string      `json:"birthDate"`
	Age       *int         `json:"age"`
	Phone     *string      `json:"phone"`
	Email     *string      `json:"email"`
	Address   *string      `json:"address"`
	Passport  *string      `json:"passport"`
	Medical   *MedicalInfo `json:"medical"`
}

type MedicalInfo struct {
	Number     string  `json:"number"`
	IssuedAt   *string `json:"issuedAt"`
	ValidUntil *string `json:"validUntil"`
	Status     string  `json:"status"` // valid | expiring | expired | unknown
	MonthsLeft int     `json:"monthsLeft"`
}

// Блок 2. Сведения об обучении и договоре
type ProfileTraining struct {
	Contract       *ContractInfo   `json:"contract"`
	Group          *GroupInfo      `json:"group"`
	Category       *string         `json:"category"`
	PlannedEndDate *string         `json:"plannedEndDate"`
	Teacher        *TeacherInfo    `json:"teacher"`
	Instructor     *InstructorInfo `json:"instructor"`
	Vehicle        *VehicleInfo    `json:"vehicle"`
	Site           *SiteInfo       `json:"site"`
	Archive        *ArchiveInfo    `json:"archive"`
}

type ContractInfo struct {
	Number string  `json:"number"`
	Date   *string `json:"date"`
}

type GroupInfo struct {
	Name string  `json:"name"`
	Form *string `json:"form"` // day | evening
}

type TeacherInfo struct {
	Name string  `json:"name"`
	Room *string `json:"room"`
}

type InstructorInfo struct {
	Name            string `json:"name"`
	ExperienceYears *int   `json:"experienceYears"`
}

type VehicleInfo struct {
	Model        string  `json:"model"`
	Plate        string  `json:"plate"`
	Transmission *string `json:"transmission"`
	Note         *string `json:"note"`
}

type SiteInfo struct {
	Name    string  `json:"name"`
	Address *string `json:"address"`
}

type ArchiveInfo struct {
	PackageNumber    *string `json:"packageNumber"`
	ConsentsReceived bool    `json:"consentsReceived"`
}

// PUT /students/me — что ученик может менять сам
type UpdateContactsRequest struct {
	Phone   string `json:"phone"`
	Email   string `json:"email"`
	Address string `json:"address"`
}

// Элемент списка документов
type DocumentResponse struct {
	ID         int64   `json:"id"`
	Type       string  `json:"type"` // passport | medical | other
	Number     string  `json:"number"`
	IssuedAt   *string `json:"issuedAt"`
	IssuedBy   *string `json:"issuedBy"`
	ValidUntil *string `json:"validUntil"`
}

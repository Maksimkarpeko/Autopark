package model

// LessonRow — одно занятие (теория или практика) в плоском виде, как оно приходит из SQL.
type LessonRow struct {
	Kind        string // "theory" | "practice"
	ID          int64
	Date        string
	StartTime   string
	EndTime     string
	Hours       int
	Topic       string
	Description *string
	Status      string  // planned | done | cancelled
	Attendance  *string // present | absent_excused | absent | nil (не отмечено)

	PersonLast   *string // преподаватель (теория) или инструктор (практика)
	PersonFirst  *string
	PersonMiddle *string

	VehicleBrand *string
	VehicleModel *string
	VehiclePlate *string

	PlaceName    *string
	PlaceAddress *string
}

// HoursStats — сводка по обучению для карточек расписания и для профиля.
type HoursStats struct {
	DoneTheory   int // проведено теоретических занятий
	DonePractice int // проведено практических
	TheoryHours  int // академические часы теории, на которых ученик присутствовал
	DrivingHours int // то же для вождения
	TheoryTotal  int // норматив по программе группы
	DrivingTotal int
	Attended     int // сколько занятий посещено
	Missed       int // сколько пропущено
	LastMiss     *MissInfo
}

type MissInfo struct {
	Excused bool
	Reason  *string
}

// TheoryLesson / PracticeLesson — данные для записи в базу.
type TheoryLesson struct {
	ID          int64
	GroupID     int64
	TeacherID   *int64
	Topic       string
	Description *string
	Date        string
	StartTime   string
	EndTime     string
	Hours       int
	Location    *string // аудитория
	Address     *string // корпус
	Format      *string // «Очный лекторий»
}

type PracticeLesson struct {
	ID           int64
	StudentID    int64
	InstructorID *int64
	VehicleID    *int64
	SiteID       *int64
	Topic        string
	Description  *string
	Date         string
	StartTime    string
	EndTime      string
	Hours        int
	Spot         *string // площадка / сектор
}

// StaffLessonRow — занятие любого вида для окон сотрудников (теория и практика в одном виде).
type StaffLessonRow struct {
	Kind        string // theory | practice
	ID          int64
	Date        string
	StartTime   string
	EndTime     string
	Hours       int
	Topic       string
	Description *string
	Status      string
	Location    *string // теория: аудитория; практика: сектор площадки
	Address     *string
	Format      *string

	GroupID       *int64
	GroupName     *string
	GroupCategory *string
	StudentsCount int // размер группы (для лекций)

	PersonID     *int64 // преподаватель (теория) или инструктор (практика)
	PersonLast   *string
	PersonFirst  *string
	PersonMiddle *string

	StudentID     *int64 // только практика
	StudentLast   *string
	StudentFirst  *string
	StudentMiddle *string

	VehicleID    *int64
	VehicleBrand *string
	VehicleModel *string
	VehiclePlate *string
	SiteID       *int64
	SiteName     *string

	Present int // сколько отметок «был / не был / по уважительной»
	Absent  int
	Excused int
}

// Conflict — одно найденное пересечение в расписании.
type Conflict struct {
	Reason string // teacher | group | room | student | instructor | vehicle | group_student
	Kind   string
	ID     int64
	Start  string
	End    string
	Label  string
}
